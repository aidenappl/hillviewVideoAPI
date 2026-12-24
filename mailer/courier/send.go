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

// Sends go through Courier's own API: POST {base}/v1/send with the app key
// (HILLVIEW_COURIER_KEY), naming a template and its data.

// SendTimeout bounds one send.
const SendTimeout = 30 * time.Second

var sendClient = &http.Client{Timeout: SendTimeout}

// Response is Courier's answer to a send. A non-2xx answer is not an error (it is logged);
// an error is a transport failure.
type Response struct {
	StatusCode int
	Body       string
}

// Mail is one templated email to one recipient: the /v1/send body.
type Mail struct {
	From     string         `json:"from"`
	FromName string         `json:"from_name,omitempty"`
	To       string         `json:"to"`
	Subject  string         `json:"subject,omitempty"`
	Template string         `json:"template"`
	Group    string         `json:"group,omitempty"`
	Data     map[string]any `json:"data"`
}

// Send sends m through Courier at base (https://courier.appleby.cloud) with key.
func Send(base, key string, m Mail) (*Response, error) {
	body, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("courier: encoding the send: %w", err)
	}
	req, err := http.NewRequest(http.MethodPost, base+"/v1/send", bytes.NewReader(body))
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
