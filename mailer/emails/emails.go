// Package emails builds every HillviewTV email for Courier's org template `generic`: the
// content (title, body HTML, one button), the brand (Brand) and the /v1/send body (Build).
// It reads no environment, so its tests write the variants the test sends use.
package emails

import (
	"github.com/hillview.tv/videoAPI/mailer/courier"
)

// From is the sender of every HillviewTV email.
const (
	FromEmail = "notifications@hillview.tv"
	FromName  = "HillviewTV"
)

// Email is one email's content for the generic template: Title is required; Body is HTML
// (escape anything a user typed); Button is the one primary action.
type Email struct {
	To          string
	Group       string // a Courier unsubscribe group, "" for transactional mail
	Preheader   string
	Title       string
	Subtitle    string
	Body        string
	ButtonText  string
	ButtonURL   string
	NoUnsubLink bool // hide_unsubscribe: not a subscription (e.g. a confirm link)
}

// Build is the /v1/send body for e.
func Build(e Email) courier.Mail {
	data := Brand(map[string]any{"title": e.Title, "body": e.Body})
	for k, v := range map[string]string{"preheader": e.Preheader, "subtitle": e.Subtitle, "action_button_text": e.ButtonText, "action_button_url": e.ButtonURL} {
		if v != "" {
			data[k] = v
		}
	}
	if e.NoUnsubLink {
		data["hide_unsubscribe"] = true
	}
	return courier.Mail{From: FromEmail, FromName: FromName, To: e.To, Template: courier.GenericTemplate, Group: e.Group, Data: data}
}

// NewsletterConfirm is the double opt-in mail: transactional (no group), and no
// unsubscribe link, since nothing is subscribed yet.
func NewsletterConfirm(to, link string) Email {
	return Email{
		To:          to,
		Preheader:   "One click to start getting new HillviewTV videos by email.",
		Title:       "Confirm your subscription",
		Body:        "<p>Someone, hopefully you, asked to get HillviewTV updates at this address.</p><p>The link works for 7 days. If this wasn't you, ignore this email and you won't be subscribed.</p>",
		ButtonText:  "Confirm subscription",
		ButtonURL:   link,
		NoUnsubLink: true,
	}
}

// NewsletterWelcome follows a confirmed sign-up, in the newsletter group.
func NewsletterWelcome(to string) Email {
	return Email{
		To:         to,
		Group:      courier.NewsletterGroup,
		Preheader:  "We'll email you when new HillviewTV playlists go up.",
		Title:      "You’re on the list", // typographic apostrophe: Courier HTML-escapes the subject (a plain ' arrives as &apos;)
		Body:       "<p>Thanks for subscribing. We'll email you when we post new playlists, starting with MPCSD Drama productions.</p>",
		ButtonText: "Watch HillviewTV",
		ButtonURL:  "https://hillview.tv/content",
	}
}
