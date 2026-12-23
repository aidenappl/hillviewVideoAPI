package courier

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

// Sends go through Courier's SendGrid-compatible API: POST {compatURL}/v3/mail/send with the
// app key. The body is the SendGrid v3 shape this service always sent (the same bytes
// sendgrid-go produced before SendGrid was retired, APL-1084), so Courier resolves the same
// template slugs, groups and unsubscribe handling.

// SendTimeout bounds one send (sendgrid-go had none).
const SendTimeout = 30 * time.Second

var sendClient = &http.Client{Timeout: SendTimeout}

// Response is Courier's answer to a send. As with sendgrid-go, a non-2xx answer is not an
// error (it is logged); an error is a transport failure.
type Response struct {
	StatusCode int
	Body       string
}

// TemplateMail is one templated email to one recipient.
type TemplateMail struct {
	TemplateID  string
	FromEmail   string
	FromName    string
	ToName      string
	ToEmail     string
	DynamicData map[string]interface{}
}

type address struct {
	Name  string `json:"name,omitempty"`
	Email string `json:"email,omitempty"`
}

type personalization struct {
	To                  []*address             `json:"to,omitempty"`
	DynamicTemplateData map[string]interface{} `json:"dynamic_template_data,omitempty"`
}

// message is the subset of SendGrid's v3 mail/send body used here, fields in sendgrid-go's
// order.
type message struct {
	From             *address          `json:"from,omitempty"`
	Personalizations []personalization `json:"personalizations,omitempty"`
	TemplateID       string            `json:"template_id,omitempty"`
}

// SendTemplate sends m through Courier's compat API at compatURL with key.
func SendTemplate(compatURL, key string, m TemplateMail) (*Response, error) {
	body, err := json.Marshal(message{
		From: &address{Name: m.FromName, Email: m.FromEmail},
		Personalizations: []personalization{{
			To:                  []*address{{Name: m.ToName, Email: m.ToEmail}},
			DynamicTemplateData: m.DynamicData,
		}},
		TemplateID: m.TemplateID,
	})
	if err != nil {
		return nil, fmt.Errorf("courier: encoding the send: %w", err)
	}
	req, err := http.NewRequest(http.MethodPost, compatURL+"/v3/mail/send", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("courier: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	res, err := sendClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("courier: send: %w", err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	out := &Response{StatusCode: res.StatusCode, Body: string(raw)}
	if res.StatusCode >= 300 {
		log.Printf("courier send: status %d: %s", res.StatusCode, out.Body)
	}
	return out, nil
}
