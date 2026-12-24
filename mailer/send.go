package mailer

import (
	"fmt"

	"github.com/hillview.tv/videoAPI/env"
	"github.com/hillview.tv/videoAPI/mailer/courier"
	"github.com/hillview.tv/videoAPI/mailer/emails"
)

// Mail goes through Courier only (SendGrid retired 2026-12-23, APL-1084): POST /v1/send at
// Courier's API root (from COURIER_SENDGRID_URL) with HILLVIEW_COURIER_KEY, every email the
// hillview org's template `generic` built by package emails (courier.Send).

// Send sends e through Courier. A non-2xx answer is returned (and logged), not an error.
func Send(e emails.Email) (*courier.Response, error) {
	res, err := courier.Send(courier.RESTBase(env.CourierSendGridURL), env.CourierKey, emails.Build(e))
	if err != nil {
		return nil, fmt.Errorf("failed to send message: %w", err)
	}
	return res, nil
}
