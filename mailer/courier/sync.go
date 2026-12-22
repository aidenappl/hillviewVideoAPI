// Package courier holds the email templates and unsubscribe groups Hillview keeps in Courier,
// and Sync, which puts them there. It reads no environment, so courier-sync runs without the
// API's config.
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

// CourierTemplate is one template courier-sync puts into Courier. Slug is the SendGrid
// template id the code sends (a valid Courier slug), so Courier's /compat/sendgrid resolves
// template_id unchanged. Group, if set, is the unsubscribe group: Courier adds the
// List-Unsubscribe header and fills {{unsubscribe}}.
type CourierTemplate struct {
	Slug, Name, Subject, HTML, Group string
}

// Sync puts every group and template into Courier's app (the key's) and publishes each
// template: PUT /v1/groups/{slug}, PUT /v1/templates/{slug}, POST /v1/templates/{slug}/publish.
// It returns template slug → published version.
func Sync(ctx context.Context, baseURL, key string) (map[string]int, error) {
	c := &courierREST{base: strings.TrimRight(baseURL, "/"), key: key, http: &http.Client{Timeout: 30 * time.Second}}
	out := map[string]int{}
	for _, g := range CourierGroups {
		body := map[string]string{"name": g.Name, "kind": g.Kind, "description": g.Description}
		if err := c.do(ctx, http.MethodPut, "/v1/groups/"+url.PathEscape(g.Slug), body, nil); err != nil {
			return out, fmt.Errorf("group %s: %w", g.Slug, err)
		}
	}
	for _, t := range CourierTemplates {
		path := "/v1/templates/" + url.PathEscape(t.Slug)
		draft := map[string]any{"name": t.Name, "subject": t.Subject, "html": t.HTML, "text": ""}
		if t.Group != "" {
			draft["group"] = t.Group
		}
		if err := c.do(ctx, http.MethodPut, path, draft, nil); err != nil {
			return out, fmt.Errorf("template %s: %w", t.Slug, err)
		}
		var pub struct {
			Version int `json:"version"`
		}
		if err := c.do(ctx, http.MethodPost, path+"/publish", nil, &pub); err != nil {
			return out, fmt.Errorf("publish %s: %w", t.Slug, err)
		}
		out[t.Slug] = pub.Version
	}
	return out, nil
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
