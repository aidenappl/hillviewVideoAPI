package courier

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// RESTBase is Courier's API root from its SendGrid-compat URL
// (https://courier.appleby.cloud/compat/sendgrid → https://courier.appleby.cloud).
func RESTBase(compatURL string) string {
	return strings.TrimSuffix(strings.TrimRight(compatURL, "/"), "/compat/sendgrid")
}

// Unsubscribe suppresses email in Courier's newsletter group (POST /v1/suppressions).
func Unsubscribe(base, key, email string) error {
	raw, _ := json.Marshal(map[string]string{"email": email, "group": NewsletterGroup, "reason": "unsubscribe"})
	req, err := http.NewRequest(http.MethodPost, base+"/v1/suppressions", bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	res, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		return fmt.Errorf("courier: failed to unsubscribe %s: status %d", email, res.StatusCode)
	}
	return nil
}

// Resubscribe lifts email's unsubscribe in Courier's newsletter group after a confirmed
// sign-up (POST /v1/suppressions/resubscribe, APL-1010). Courier never lifts bounces or
// complaints this way; suppressed is why the address is still blocked, or "".
func Resubscribe(base, key, email string) (suppressed string, err error) {
	raw, _ := json.Marshal(map[string]string{"email": email, "group": NewsletterGroup})
	req, err := http.NewRequest(http.MethodPost, base+"/v1/suppressions/resubscribe", bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	res, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("courier: failed to resubscribe %s: status %d", email, res.StatusCode)
	}
	var out struct {
		Suppressed *string `json:"suppressed"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return "", fmt.Errorf("courier: resubscribe answer: %w", err)
	}
	if out.Suppressed != nil {
		return *out.Suppressed, nil
	}
	return "", nil
}
