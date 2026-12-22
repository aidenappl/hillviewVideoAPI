package mailer

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hillview.tv/videoAPI/env"
	"github.com/hillview.tv/videoAPI/mailer/courier"
)

var unsubscribeClient = &http.Client{Timeout: 15 * time.Second}

// GlobalUnsubscribe stops newsletter mail to email. With MAIL_PROVIDER=courier it suppresses
// the address in Courier's newsletter group; otherwise (sendgrid, both) it adds a SendGrid
// global suppression, as before.
func GlobalUnsubscribe(email string) error {
	if env.MailProvider == "courier" {
		return courierUnsubscribe(courierRESTBase(env.CourierSendGridURL), env.CourierKey, email)
	}
	raw, _ := json.Marshal(map[string][]string{"recipient_emails": {email}})
	req, err := http.NewRequest(http.MethodPost, "https://api.sendgrid.com/v3/asm/suppressions/global", bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Add("Authorization", "Bearer "+env.SendgridAPIKey)
	req.Header.Add("Content-Type", "application/json")
	res, err := unsubscribeClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		return fmt.Errorf("failed to unsubscribe email: %s", email)
	}
	return nil
}

// courierRESTBase is Courier's API root from its SendGrid-compat URL
// (https://courier.appleby.cloud/compat/sendgrid → https://courier.appleby.cloud).
func courierRESTBase(compatURL string) string {
	return strings.TrimSuffix(strings.TrimRight(compatURL, "/"), "/compat/sendgrid")
}

func courierUnsubscribe(base, key, email string) error {
	raw, _ := json.Marshal(map[string]string{"email": email, "group": courier.NewsletterGroup, "reason": "unsubscribe"})
	req, err := http.NewRequest(http.MethodPost, base+"/v1/suppressions", bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	res, err := unsubscribeClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		return fmt.Errorf("courier: failed to unsubscribe %s: status %d", email, res.StatusCode)
	}
	return nil
}
