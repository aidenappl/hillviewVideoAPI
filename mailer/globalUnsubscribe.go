package mailer

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/hillview.tv/videoAPI/env"
	"github.com/hillview.tv/videoAPI/mailer/courier"
)

var unsubscribeClient = &http.Client{Timeout: 15 * time.Second}

// NewsletterResubscribe undoes an earlier newsletter unsubscribe after the person confirms a
// new sign-up. With MAIL_PROVIDER=courier it lifts the Courier newsletter-group unsubscribe;
// suppressed is why Courier still blocks the address (a bounce, a complaint), or "". Other
// providers have nothing to lift here.
func NewsletterResubscribe(email string) (suppressed string, err error) {
	if env.MailProvider != "courier" {
		return "", nil
	}
	return courier.Resubscribe(courier.RESTBase(env.CourierSendGridURL), env.CourierKey, email)
}

// GlobalUnsubscribe stops newsletter mail to email. With MAIL_PROVIDER=courier it suppresses
// the address in Courier's newsletter group; otherwise (sendgrid, both) it adds a SendGrid
// global suppression, as before.
func GlobalUnsubscribe(email string) error {
	if env.MailProvider == "courier" {
		return courier.Unsubscribe(courier.RESTBase(env.CourierSendGridURL), env.CourierKey, email)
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
