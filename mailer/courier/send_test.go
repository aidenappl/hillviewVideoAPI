package courier

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

var testMail = Mail{From: "notifications@hillview.tv", FromName: "HillviewTV", To: "a@b.c", Template: GenericTemplate, Group: NewsletterGroup,
	Data: map[string]any{"title": "T", "body": "<p>x &amp; y</p>"}}

func fakeCourier(t *testing.T, status int, check func(r *http.Request, body []byte)) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		check(r, b)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"error":{}}`))
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestSend(t *testing.T) {
	calls := 0
	url := fakeCourier(t, http.StatusAccepted, func(r *http.Request, body []byte) {
		calls++
		if r.Method != http.MethodPost || r.URL.Path != "/v1/send" {
			t.Errorf("%s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer crr_test_key" || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("headers = %v", r.Header)
		}
		var got map[string]any
		if err := json.Unmarshal(body, &got); err != nil {
			t.Fatal(err)
		}
		if got["template"] != "generic" || got["group"] != "newsletter" || got["to"] != "a@b.c" || got["from"] != "notifications@hillview.tv" || got["from_name"] != "HillviewTV" {
			t.Errorf("body = %s", body)
		}
		if _, ok := got["subject"]; ok {
			t.Errorf("an empty subject must be left out: %s", body)
		}
		if d, _ := got["data"].(map[string]any); d["title"] != "T" {
			t.Errorf("data = %v", got["data"])
		}
	})
	res, err := Send(url, "crr_test_key", testMail)
	if err != nil || res.StatusCode != http.StatusAccepted || calls != 1 {
		t.Fatalf("res = %+v, err = %v, calls = %d", res, err, calls)
	}
}

// A non-2xx answer comes back as the response (and is logged), not as an error.
func TestSendRefusalIsNotAnError(t *testing.T) {
	url := fakeCourier(t, http.StatusUnauthorized, func(*http.Request, []byte) {})
	res, err := Send(url, "bad", testMail)
	if err != nil || res.StatusCode != http.StatusUnauthorized || res.Body != `{"error":{}}` {
		t.Fatalf("res = %+v, err = %v", res, err)
	}
}

func TestSendTransportError(t *testing.T) {
	if _, err := Send("http://127.0.0.1:1", "k", testMail); err == nil {
		t.Fatal("want a transport error")
	}
}
