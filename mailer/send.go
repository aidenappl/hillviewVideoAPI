package mailer

import (
	"fmt"

	"github.com/hillview.tv/videoAPI/env"
	"github.com/hillview.tv/videoAPI/mailer/courier"
)

// Mail goes through Courier only (SendGrid retired 2026-12-23, APL-1084), over Courier's
// SendGrid-compatible API at COURIER_SENDGRID_URL with HILLVIEW_COURIER_KEY: see
// courier.SendTemplate. MAIL_PROVIDER and SENDGRID_API_KEY are no longer read.

type SendTemplateRequest = courier.TemplateMail

// SendTemplate sends one templated email through Courier. A non-2xx answer is returned (and
// logged), not an error, as before.
func SendTemplate(req SendTemplateRequest) (*courier.Response, error) {
	res, err := courier.SendTemplate(env.CourierSendGridURL, env.CourierKey, req)
	if err != nil {
		return nil, fmt.Errorf("failed to send message: %w", err)
	}
	return res, nil
}
