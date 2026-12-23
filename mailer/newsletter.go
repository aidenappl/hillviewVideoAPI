package mailer

import (
	"github.com/hillview.tv/videoAPI/env"
	"github.com/hillview.tv/videoAPI/mailer/courier"
)

// NewsletterResubscribe undoes an earlier newsletter unsubscribe after the person confirms a
// new sign-up: it lifts the Courier newsletter-group unsubscribe. suppressed is why Courier
// still blocks the address (a bounce, a complaint), or "".
func NewsletterResubscribe(email string) (suppressed string, err error) {
	return courier.Resubscribe(courier.RESTBase(env.CourierSendGridURL), env.CourierKey, email)
}

// GlobalUnsubscribe stops newsletter mail to email: it suppresses the address in Courier's
// newsletter group (SendGrid's global suppression is gone with SendGrid, APL-1084).
func GlobalUnsubscribe(email string) error {
	return courier.Unsubscribe(courier.RESTBase(env.CourierSendGridURL), env.CourierKey, email)
}
