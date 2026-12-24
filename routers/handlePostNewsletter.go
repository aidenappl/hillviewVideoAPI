package routers

import (
	"log"
	"net/http"

	"github.com/hillview.tv/videoAPI/db"
	"github.com/hillview.tv/videoAPI/env"
	"github.com/hillview.tv/videoAPI/mailer"
	"github.com/hillview.tv/videoAPI/mailer/emails"
	"github.com/hillview.tv/videoAPI/newsletter"
	"github.com/hillview.tv/videoAPI/query"
)

// Newsletter is the double opt-in sign-up (APL-998): POST /newsletter mails a confirm link,
// GET /newsletter/confirm shows a button whose POST subscribes. Both are Courier's org template `generic` (package
// emails); the confirm is transactional, the welcome is in the newsletter group.
var Newsletter = func() *newsletter.Service {
	s := newsletter.NewService(env.JWTSigningKey, env.PublicAPIURL+"/newsletter/confirm", env.NewsletterConfirmedURL)
	s.SendConfirm = func(email, link string) error {
		_, err := mailer.Send(emails.NewsletterConfirm(email, link))
		return err
	}
	s.Subscribe = func(email string) error {
		if err := query.ConfirmNewsletterSignup(db.DB, email); err != nil {
			return err
		}
		// A confirmed sign-up is a fresh opt-in: lift an earlier newsletter unsubscribe in
		// Courier so the welcome and later newsletters aren't suppressed (APL-1010).
		if still, err := mailer.NewsletterResubscribe(email); err != nil {
			log.Println("newsletter: resubscribe in Courier failed:", err)
		} else if still != "" {
			log.Println("newsletter: address still suppressed in Courier:", still)
		}
		_, err := mailer.Send(emails.NewsletterWelcome(email))
		if err != nil {
			log.Println("newsletter: welcome email failed:", err)
		}
		return nil
	}
	return s
}()

func HandlePostNewsletter(w http.ResponseWriter, r *http.Request) { Newsletter.HandleSignup(w, r) }

// HandleConfirmNewsletterPage is GET /newsletter/confirm: a page with a button, never a subscribe.
func HandleConfirmNewsletterPage(w http.ResponseWriter, r *http.Request) {
	Newsletter.HandleConfirmPage(w, r)
}

// HandleConfirmNewsletter is POST /newsletter/confirm: subscribes.
func HandleConfirmNewsletter(w http.ResponseWriter, r *http.Request) {
	Newsletter.HandleConfirm(w, r)
}
