package newsletter

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

type fake struct {
	sent       map[string]string // email → link
	subscribed []string
}

func newTest(t *testing.T) (*Service, *fake, *time.Time) {
	t.Helper()
	f := &fake{sent: map[string]string{}}
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	s := NewService("secret", "https://api.test/newsletter/confirm", "https://hillview.test/content?subscribed=1")
	s.Signer.now, s.PerIP.now, s.PerAddress.now = clock, clock, clock
	s.SendConfirm = func(email, link string) error { f.sent[email] = link; return nil }
	s.Subscribe = func(email string) error { f.subscribed = append(f.subscribed, email); return nil }
	return s, f, &now
}

func signup(s *Service, email, ip string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, "/newsletter", strings.NewReader(`{"email":"`+email+`"}`))
	r.Header.Set("X-Real-IP", ip)
	w := httptest.NewRecorder()
	s.HandleSignup(w, r)
	return w
}

func tokenOf(link string) string {
	u, _ := url.Parse(link)
	return u.Query().Get("token")
}

func getPage(s *Service, link string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	s.HandleConfirmPage(w, httptest.NewRequest(http.MethodGet, link, nil))
	return w
}

// confirm POSTs the link's token as the page's form does.
func confirm(s *Service, link string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, "/newsletter/confirm", strings.NewReader(url.Values{"token": {tokenOf(link)}}.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	s.HandleConfirm(w, r)
	return w
}

func TestOptInSubscribesOnlyAfterClick(t *testing.T) {
	s, f, _ := newTest(t)
	if w := signup(s, "Sam@Example.org", "1.1.1.1"); w.Code != http.StatusAccepted {
		t.Fatalf("signup %d %s", w.Code, w.Body)
	}
	if len(f.subscribed) != 0 {
		t.Fatal("subscribed before the click")
	}
	link := f.sent["sam@example.org"]
	if !strings.HasPrefix(link, "https://api.test/newsletter/confirm?token=") {
		t.Fatalf("link %q", link)
	}
	for i := 0; i < 3; i++ { // scanners may GET it repeatedly
		p := getPage(s, link)
		if p.Code != http.StatusOK {
			t.Fatalf("page %d %s", p.Code, p.Body)
		}
		csp := p.Header().Get("Content-Security-Policy")
		if !strings.Contains(csp, "default-src 'none'") || !strings.Contains(csp, "style-src 'unsafe-inline'") || !strings.HasPrefix(p.Header().Get("Content-Type"), "text/html") {
			t.Fatalf("headers %v", p.Header())
		}
		b := p.Body.String()
		if !strings.Contains(b, `method="post"`) || !strings.Contains(b, `action="https://api.test/newsletter/confirm"`) ||
			!strings.Contains(b, `value="`+tokenOf(link)+`"`) || !strings.Contains(b, "Confirm subscription") ||
			strings.Contains(b, "<script") || strings.Contains(b, "src=") || strings.Contains(b, "<link") {
			t.Fatalf("page body %s", b)
		}
	}
	if len(f.subscribed) != 0 {
		t.Fatal("GET subscribed")
	}
	w := confirm(s, link)
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "https://hillview.test/content?subscribed=1" {
		t.Fatalf("confirm %d %v", w.Code, w.Header())
	}
	if len(f.subscribed) != 1 || f.subscribed[0] != "sam@example.org" {
		t.Fatalf("subscribed %v", f.subscribed)
	}
}

func TestConfirmRejectsTamperedAndExpired(t *testing.T) {
	s, f, now := newTest(t)
	signup(s, "sam@example.org", "1.1.1.1")
	link := f.sent["sam@example.org"]
	u, _ := url.Parse(link)
	tok := u.Query().Get("token")
	payload, sig, _ := strings.Cut(tok, ".")
	forged := NewSigner("other").Token("eve@example.org")
	for name, bad := range map[string]string{
		"empty": "", "garbage": "abc", "swapped sig": payload + "." + strings.Split(forged, ".")[1],
		"other key": forged, "truncated sig": payload + "." + sig[:10],
	} {
		link := "/newsletter/confirm?token=" + url.QueryEscape(bad)
		if w := confirm(s, link); w.Code != http.StatusBadRequest {
			t.Errorf("POST %s: %d", name, w.Code)
		}
		if w := getPage(s, link); w.Code != http.StatusBadRequest || strings.Contains(w.Body.String(), "<form") || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") {
			t.Errorf("GET %s: %d %s", name, w.Code, w.Body)
		}
	}
	*now = now.Add(ConfirmTTL + time.Minute)
	if w := getPage(s, link); w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "expired") {
		t.Fatalf("expired page: %d %s", w.Code, w.Body)
	}
	if w := confirm(s, link); w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "expired") {
		t.Fatalf("expired: %d %s", w.Code, w.Body)
	}
	if len(f.subscribed) != 0 {
		t.Fatalf("subscribed %v", f.subscribed)
	}
}

func TestPerIPLimit(t *testing.T) {
	s, _, now := newTest(t)
	for i := 0; i < 5; i++ {
		if w := signup(s, "u"+string(rune('a'+i))+"@example.org", "2.2.2.2"); w.Code != http.StatusAccepted {
			t.Fatalf("signup %d: %d", i, w.Code)
		}
	}
	if w := signup(s, "z@example.org", "2.2.2.2"); w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") == "" {
		t.Fatalf("6th from one IP: %d", w.Code)
	}
	if w := signup(s, "y@example.org", "3.3.3.3"); w.Code != http.StatusAccepted {
		t.Fatalf("other IP: %d", w.Code)
	}
	*now = now.Add(time.Hour)
	if w := signup(s, "x@example.org", "2.2.2.2"); w.Code != http.StatusAccepted {
		t.Fatalf("after the hour: %d", w.Code)
	}
}

func TestPerAddressLimit(t *testing.T) {
	s, f, now := newTest(t)
	signup(s, "sam@example.org", "1.1.1.1")
	if w := signup(s, "SAM@example.org", "4.4.4.4"); w.Code != http.StatusTooManyRequests {
		t.Fatalf("2nd for the address from another IP: %d", w.Code)
	}
	if len(f.sent) != 1 {
		t.Fatalf("sent %v", f.sent)
	}
	*now = now.Add(24 * time.Hour)
	if w := signup(s, "sam@example.org", "4.4.4.4"); w.Code != http.StatusAccepted {
		t.Fatalf("next day: %d", w.Code)
	}
}

func TestSignupRejectsBadInput(t *testing.T) {
	s, f, _ := newTest(t)
	for _, e := range []string{"", "nope", `Eve <eve@example.org>`} {
		if w := signup(s, e, "1.1.1.1"); w.Code != http.StatusBadRequest {
			t.Errorf("%q: %d", e, w.Code)
		}
	}
	if len(f.sent) != 0 {
		t.Fatal("mailed on bad input")
	}
}

func TestClientIPIgnoresForwardedFor(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/", nil)
	r.RemoteAddr = "9.9.9.9:1234"
	r.Header.Set("X-Forwarded-For", "6.6.6.6")
	if ip := ClientIP(r); ip != "9.9.9.9" {
		t.Fatalf("%s", ip)
	}
}

func TestConfirmPOSTIgnoresQueryToken(t *testing.T) {
	s, f, _ := newTest(t)
	signup(s, "sam@example.org", "1.1.1.1")
	r := httptest.NewRequest(http.MethodPost, f.sent["sam@example.org"], nil)
	w := httptest.NewRecorder()
	s.HandleConfirm(w, r)
	if w.Code != http.StatusBadRequest || len(f.subscribed) != 0 {
		t.Fatalf("%d %v", w.Code, f.subscribed)
	}
}
