package mailer

import (
	"fmt"
	"log"

	"github.com/hillview.tv/videoAPI/env"
	"github.com/sendgrid/rest"
	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

// GetSendgridClient is the direct SendGrid client (api.sendgrid.com).
func GetSendgridClient() *sendgrid.Client {
	return sendgrid.NewSendClient(env.SendgridAPIKey)
}

// GetCourierClient is the same sendgrid-go client pointed at Courier's
// SendGrid-compatible API (POST {CourierSendGridURL}/v3/mail/send).
func GetCourierClient() *sendgrid.Client {
	req := sendgrid.GetRequest(env.CourierKey, "/v3/mail/send", env.CourierSendGridURL)
	req.Method = "POST"
	return &sendgrid.Client{Request: req}
}

// send routes a message by MAIL_PROVIDER: sendgrid (default), courier, or
// both (SendGrid delivers; Courier gets a shadow copy whose failure is only
// logged).
func send(message *mail.SGMailV3) (*rest.Response, error) {
	switch env.MailProvider {
	case "courier":
		return GetCourierClient().Send(message)
	case "both":
		res, err := GetSendgridClient().Send(message)
		go shadow(message)
		return res, err
	default:
		return GetSendgridClient().Send(message)
	}
}

func shadow(message *mail.SGMailV3) {
	res, err := GetCourierClient().Send(message)
	if err != nil {
		log.Printf("courier shadow send failed: %v", err)
		return
	}
	if res.StatusCode >= 300 {
		log.Printf("courier shadow send: %s", fmt.Sprintf("status %d: %s", res.StatusCode, res.Body))
	}
}
