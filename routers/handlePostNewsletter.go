package routers

import (
	"log"
	"net/http"

	"github.com/hillview.tv/videoAPI/db"
	"github.com/hillview.tv/videoAPI/env"
	"github.com/hillview.tv/videoAPI/mailer"
	"github.com/hillview.tv/videoAPI/mailer/courier"
	"github.com/hillview.tv/videoAPI/newsletter"
	"github.com/hillview.tv/videoAPI/query"
)

// Newsletter is the double opt-in sign-up (APL-998): POST /newsletter mails a confirm link,
// GET /newsletter/confirm shows a button whose POST subscribes. Both templates go through the newsletter template and
// Courier group.
var Newsletter = func() *newsletter.Service {
	s := newsletter.NewService(env.JWTSigningKey, env.PublicAPIURL+"/newsletter/confirm", env.NewsletterConfirmedURL)
	s.SendConfirm = func(email, link string) error {
		_, err := mailer.SendTemplate(mailer.SendTemplateRequest{
			TemplateID: courier.NewsletterTemplateID,
			FromEmail:  "notifications@hillview.tv",
			FromName:   "HillviewTV Notifications",
			ToName:     email,
			ToEmail:    email,
			DynamicData: map[string]interface{}{
				"title":              "Confirm your subscription",
				"body":               "Hello!\n\nSomeone (hopefully you) asked to get HillviewTV notifications at this address. Confirm below to start receiving them.\n\nIf this wasn't you, ignore this email: you won't be subscribed. The link works for 7 days.",
				"action_button_url":  link,
				"action_button_text": "Confirm subscription",
				"email":              email,
			},
		})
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
		_, err := mailer.SendTemplate(mailer.SendTemplateRequest{
			TemplateID: courier.NewsletterTemplateID,
			FromEmail:  "notifications@hillview.tv",
			FromName:   "HillviewTV Notifications",
			ToName:     email,
			ToEmail:    email,
			DynamicData: map[string]interface{}{
				"title":             "You're On The List!",
				"body":              "Hello!\n\nYou've successfully signed up for HillviewTV notifications. For now, we're only notifying you when we upload new playlists for MPCSD Drama Productions, but we'll give you more controls for additional curation in the future!\n\nYou can unsubscribe any time at the link at the bottom of this and any other HillviewTV newsletter email.\n\nThanks and enjoy the content!",
				"action_button_url": "https://hillview.tv/content",
				"email":             email,
			},
		})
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
