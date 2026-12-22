package mailer

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCourierRESTBase(t *testing.T) {
	for in, want := range map[string]string{
		"https://courier.appleby.cloud/compat/sendgrid": "https://courier.appleby.cloud",
		"http://localhost:8113/compat/sendgrid/":        "http://localhost:8113",
	} {
		if got := courierRESTBase(in); got != want {
			t.Errorf("%q → %q, want %q", in, got, want)
		}
	}
}

func TestCourierUnsubscribeSuppressesInNewsletterGroup(t *testing.T) {
	var got map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/suppressions" || r.Header.Get("Authorization") != "Bearer crr_live_k" {
			http.Error(w, "bad", http.StatusBadRequest)
			return
		}
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()
	if err := courierUnsubscribe(srv.URL, "crr_live_k", "sam@example.org"); err != nil {
		t.Fatal(err)
	}
	if got["email"] != "sam@example.org" || got["group"] != "newsletter" || got["reason"] != "unsubscribe" {
		t.Fatalf("body %v", got)
	}
	if err := courierUnsubscribe(srv.URL, "wrong", "sam@example.org"); err == nil {
		t.Fatal("want error on non-201")
	}
}
