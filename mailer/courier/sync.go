// Package courier talks to Courier: Send (POST /v1/send with the org template `generic`),
// the newsletter group's suppressions, and Sync, which puts the unsubscribe groups there. It
// reads no environment, so courier-sync runs without the API's config.
package courier

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// CourierGroup is an unsubscribe group courier-sync puts into Courier.
type CourierGroup struct {
	Slug, Name, Kind, Description string
}

// Sync puts every unsubscribe group into Courier's app (the key's): PUT /v1/groups/{slug}.
// Templates aren't synced: every email sends the org template `generic` (GenericTemplate).
func Sync(ctx context.Context, baseURL, key string) error {
	c := &courierREST{base: strings.TrimRight(baseURL, "/"), key: key, http: &http.Client{Timeout: 30 * time.Second}}
	for _, g := range CourierGroups {
		body := map[string]string{"name": g.Name, "kind": g.Kind, "description": g.Description}
		if err := c.do(ctx, http.MethodPut, "/v1/groups/"+url.PathEscape(g.Slug), body, nil); err != nil {
			return fmt.Errorf("group %s: %w", g.Slug, err)
		}
	}
	return nil
}

type courierREST struct {
	base string
	key  string
	http *http.Client
}

func (c *courierREST) do(ctx context.Context, method, path string, body, out any) error {
	var r io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		r = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, r)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.key)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode >= 300 {
		return fmt.Errorf("%s %s: %d %s", method, path, res.StatusCode, strings.TrimSpace(string(raw)))
	}
	if out != nil && len(raw) > 0 {
		return json.Unmarshal(raw, out)
	}
	return nil
}
