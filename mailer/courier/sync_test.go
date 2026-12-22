package courier

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestSyncPublishesEveryTemplate(t *testing.T) {
	var mu sync.Mutex
	var calls []string
	drafts := map[string]map[string]any{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.Header.Get("Authorization") != "Bearer crr_live_k" {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		calls = append(calls, r.Method+" "+r.URL.Path)
		switch {
		case strings.HasSuffix(r.URL.Path, "/publish"):
			_, _ = w.Write([]byte(`{"version":2}`))
		case strings.HasPrefix(r.URL.Path, "/v1/templates/"):
			var d map[string]any
			_ = json.NewDecoder(r.Body).Decode(&d)
			drafts[strings.TrimPrefix(r.URL.Path, "/v1/templates/")] = d
			_, _ = w.Write([]byte(`{}`))
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer srv.Close()
	got, err := Sync(context.Background(), srv.URL, "crr_live_k")
	if err != nil {
		t.Fatal(err)
	}
	want := len(CourierGroups) + 2*len(CourierTemplates)
	if len(calls) != want {
		t.Fatalf("%d calls, want %d: %v", len(calls), want, calls)
	}
	for _, tpl := range CourierTemplates {
		if got[tpl.Slug] != 2 {
			t.Errorf("%s not published: %v", tpl.Slug, got)
		}
		if !strings.HasPrefix(tpl.Slug, "d-") || tpl.Slug != strings.ToLower(tpl.Slug) {
			t.Errorf("slug %q must be the lowercase SendGrid id", tpl.Slug)
		}
		d := drafts[tpl.Slug]
		if html, _ := d["html"].(string); !strings.Contains(html, "{{{body}}}") {
			t.Errorf("%s: body must render raw", tpl.Slug)
		}
		if g, _ := d["group"].(string); g != tpl.Group {
			t.Errorf("%s: group %q, want %q", tpl.Slug, g, tpl.Group)
		}
	}
}
