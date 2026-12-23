package courier

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// golden is the exact body sendgrid-go sent for goldenMail before SendGrid was removed
// (APL-1084): Courier's compat API must keep getting the same bytes.
const golden = `{"from":{"name":"HillviewTV Notifications","email":"notifications@hillview.tv"},"personalizations":[{"to":[{"name":"a@b.c","email":"a@b.c"}],"dynamic_template_data":{"body":"x \u003cb\u003ey\u003c/b\u003e \u0026 z","n":1,"title":"T"}}],"template_id":"d-abc"}`

var goldenMail = TemplateMail{TemplateID: "d-abc", FromEmail: "notifications@hillview.tv", FromName: "HillviewTV Notifications",
	ToName: "a@b.c", ToEmail: "a@b.c", DynamicData: map[string]interface{}{"title": "T", "body": "x <b>y</b> & z", "n": 1}}

func fakeCompat(t *testing.T, status int, check func(r *http.Request, body string)) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		check(r, string(b))
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"errors":[]}`))
	}))
	t.Cleanup(srv.Close)
	return srv.URL + "/compat/sendgrid"
}

func TestSendTemplate(t *testing.T) {
	calls := 0
	url := fakeCompat(t, http.StatusAccepted, func(r *http.Request, body string) {
		calls++
		if r.Method != http.MethodPost || r.URL.Path != "/compat/sendgrid/v3/mail/send" {
			t.Errorf("%s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer crr_test_key" || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("headers = %v", r.Header)
		}
		if body != golden {
			t.Errorf("body =\n%s\nwant\n%s", body, golden)
		}
	})
	res, err := SendTemplate(url, "crr_test_key", goldenMail)
	if err != nil || res.StatusCode != http.StatusAccepted || calls != 1 {
		t.Fatalf("res = %+v, err = %v, calls = %d", res, err, calls)
	}
}

// TestSendTemplateRefusalIsNotAnError keeps sendgrid-go's contract: a non-2xx answer comes
// back as the response (and is logged), not as an error.
func TestSendTemplateRefusalIsNotAnError(t *testing.T) {
	url := fakeCompat(t, http.StatusUnauthorized, func(*http.Request, string) {})
	res, err := SendTemplate(url, "bad", goldenMail)
	if err != nil || res.StatusCode != http.StatusUnauthorized || res.Body != `{"errors":[]}` {
		t.Fatalf("res = %+v, err = %v", res, err)
	}
}

func TestSendTemplateTransportError(t *testing.T) {
	if _, err := SendTemplate("http://127.0.0.1:1/compat/sendgrid", "k", goldenMail); err == nil {
		t.Fatal("want a transport error")
	}
}
