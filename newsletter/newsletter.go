// Package newsletter is the public newsletter sign-up with double opt-in (APL-998):
// POST /newsletter mails a signed, expiring confirm link and subscribes nothing; the address
// is subscribed only when GET /newsletter/confirm?token=… is opened. Sign-ups are rate limited
// per IP and per address. It reads no environment: the router wires env, DB and mail in.
package newsletter

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/mail"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ConfirmTTL is how long a confirm link works. Unconfirmed sign-ups are never stored, so they
// expire with the link.
const ConfirmTTL = 7 * 24 * time.Hour

var (
	ErrBadToken     = errors.New("invalid confirmation link")
	ErrExpiredToken = errors.New("confirmation link expired")
)

// Signer makes and checks confirm tokens: base64url(email "|" unix expiry) "." base64url(HMAC-SHA256).
type Signer struct {
	key []byte
	now func() time.Time
}

// NewSigner derives a key for this purpose only, so a token is never valid elsewhere.
func NewSigner(secret string) *Signer {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte("hillview newsletter opt-in v1"))
	return &Signer{key: m.Sum(nil), now: time.Now}
}

func (s *Signer) mac(payload string) []byte {
	m := hmac.New(sha256.New, s.key)
	m.Write([]byte(payload))
	return m.Sum(nil)
}

// Token for email, valid for ConfirmTTL.
func (s *Signer) Token(email string) string {
	p := email + "|" + strconv.FormatInt(s.now().Add(ConfirmTTL).Unix(), 10)
	enc := base64.RawURLEncoding
	return enc.EncodeToString([]byte(p)) + "." + enc.EncodeToString(s.mac(p))
}

// Verify returns the token's email.
func (s *Signer) Verify(token string) (string, error) {
	enc := base64.RawURLEncoding
	a, b, ok := strings.Cut(token, ".")
	if !ok {
		return "", ErrBadToken
	}
	raw, err1 := enc.DecodeString(a)
	sig, err2 := enc.DecodeString(b)
	if err1 != nil || err2 != nil || !hmac.Equal(sig, s.mac(string(raw))) {
		return "", ErrBadToken
	}
	email, exp, ok := strings.Cut(string(raw), "|")
	n, err := strconv.ParseInt(exp, 10, 64)
	if !ok || err != nil || email == "" {
		return "", ErrBadToken
	}
	if s.now().Unix() > n {
		return "", ErrExpiredToken
	}
	return email, nil
}

// Limiter is a fixed-window counter per key, in memory (one replica per stack; a restart
// resets it, which only loosens the limit briefly).
type Limiter struct {
	max    int
	window time.Duration
	now    func() time.Time
	mu     sync.Mutex
	hits   map[string]*window
}

type window struct {
	start time.Time
	n     int
}

func NewLimiter(max int, per time.Duration) *Limiter {
	return &Limiter{max: max, window: per, now: time.Now, hits: map[string]*window{}}
}

// Allow counts one hit on key and reports whether it is within the limit.
func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if len(l.hits) > 10000 {
		for k, w := range l.hits {
			if now.Sub(w.start) >= l.window {
				delete(l.hits, k)
			}
		}
	}
	w := l.hits[key]
	if w == nil || now.Sub(w.start) >= l.window {
		w = &window{start: now}
		l.hits[key] = w
	}
	if w.n >= l.max {
		return false
	}
	w.n++
	return true
}

// Service holds the sign-up flow. Subscribe stores a confirmed address (nil error when
// already subscribed is fine to report as success); SendConfirm mails the link.
type Service struct {
	Signer      *Signer
	PerIP       *Limiter // 5 per IP per hour
	PerAddress  *Limiter // 1 pending confirmation per address per day
	ConfirmURL  string   // e.g. https://api.hillview.tv/video/v1.1/newsletter/confirm
	DoneURL     string   // where the confirm click lands, e.g. https://hillview.tv/content?subscribed=1
	Subscribe   func(email string) error
	SendConfirm func(email, link string) error
}

func NewService(secret, confirmURL, doneURL string) *Service {
	return &Service{
		Signer: NewSigner(secret), PerIP: NewLimiter(5, time.Hour), PerAddress: NewLimiter(1, 24*time.Hour),
		ConfirmURL: confirmURL, DoneURL: doneURL,
	}
}

// ClientIP is the address NPM saw: X-Real-IP (set by the proxy), else the socket peer.
// X-Forwarded-For's first entry is client-supplied, so it is not trusted for limits.
func ClientIP(r *http.Request) string {
	if ip := strings.TrimSpace(r.Header.Get("X-Real-IP")); ip != "" {
		return ip
	}
	if h, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return h
	}
	return r.RemoteAddr
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// HandleSignup is POST /newsletter {"email"}: 202 and a confirm mail, 429 over a limit.
func (s *Service) HandleSignup(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	addr, err := mail.ParseAddress(strings.TrimSpace(body.Email))
	if err != nil || addr.Name != "" {
		writeErr(w, http.StatusBadRequest, "invalid email")
		return
	}
	email := strings.ToLower(addr.Address)
	if !s.PerIP.Allow("ip:" + ClientIP(r)) {
		w.Header().Set("Retry-After", "3600")
		writeErr(w, http.StatusTooManyRequests, "too many sign-ups, try again later")
		return
	}
	if !s.PerAddress.Allow("addr:" + email) {
		w.Header().Set("Retry-After", "86400")
		writeErr(w, http.StatusTooManyRequests, "a confirmation was already sent to this address, check your inbox")
		return
	}
	link := s.ConfirmURL + "?token=" + url.QueryEscape(s.Signer.Token(email))
	if err := s.SendConfirm(email, link); err != nil {
		writeErr(w, http.StatusBadGateway, "failed to send the confirmation email")
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

// HandleConfirm is GET /newsletter/confirm?token=: subscribes the address, then redirects to
// DoneURL. Opening it twice is harmless.
func (s *Service) HandleConfirm(w http.ResponseWriter, r *http.Request) {
	email, err := s.Signer.Verify(r.URL.Query().Get("token"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.Subscribe(email); err != nil {
		writeErr(w, http.StatusInternalServerError, "failed to subscribe")
		return
	}
	http.Redirect(w, r, s.DoneURL, http.StatusSeeOther)
}
