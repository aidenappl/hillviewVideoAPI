package courier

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
		if got := RESTBase(in); got != want {
			t.Errorf("%q → %q, want %q", in, got, want)
		}
	}
}

func TestCourierResubscribeLiftsNewsletterGroup(t *testing.T) {
	var got map[string]string
	answer := `{"email":"sam@example.org","group":"newsletter","removed":1,"suppressed":null}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/suppressions/resubscribe" || r.Header.Get("Authorization") != "Bearer crr_live_k" {
			http.Error(w, "bad", http.StatusBadRequest)
			return
		}
		_ = json.NewDecoder(r.Body).Decode(&got)
		_, _ = w.Write([]byte(answer))
	}))
	defer srv.Close()
	still, err := Resubscribe(srv.URL, "crr_live_k", "sam@example.org")
	if err != nil || still != "" {
		t.Fatalf("still %q err %v", still, err)
	}
	if got["email"] != "sam@example.org" || got["group"] != "newsletter" {
		t.Fatalf("body %v", got)
	}
	answer = `{"email":"sam@example.org","group":"newsletter","removed":0,"suppressed":"bounce"}`
	if still, err := Resubscribe(srv.URL, "crr_live_k", "sam@example.org"); err != nil || still != "bounce" {
		t.Fatalf("still %q err %v", still, err)
	}
	if _, err := Resubscribe(srv.URL, "wrong", "sam@example.org"); err == nil {
		t.Fatal("want error on non-200")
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
	if err := Unsubscribe(srv.URL, "crr_live_k", "sam@example.org"); err != nil {
		t.Fatal(err)
	}
	if got["email"] != "sam@example.org" || got["group"] != "newsletter" || got["reason"] != "unsubscribe" {
		t.Fatalf("body %v", got)
	}
	if err := Unsubscribe(srv.URL, "wrong", "sam@example.org"); err == nil {
		t.Fatal("want error on non-201")
	}
}
