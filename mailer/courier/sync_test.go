package courier

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestSyncPutsEveryGroup(t *testing.T) {
	var mu sync.Mutex
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.Header.Get("Authorization") != "Bearer crr_live_k" {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		calls = append(calls, r.Method+" "+r.URL.Path)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	if err := Sync(context.Background(), srv.URL, "crr_live_k"); err != nil {
		t.Fatal(err)
	}
	if len(calls) != len(CourierGroups) {
		t.Fatalf("%d calls, want %d: %v", len(calls), len(CourierGroups), calls)
	}
	for i, g := range CourierGroups {
		if calls[i] != "PUT /v1/groups/"+g.Slug {
			t.Errorf("call %d = %s", i, calls[i])
		}
	}
}
