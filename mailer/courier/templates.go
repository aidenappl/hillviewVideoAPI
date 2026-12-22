package courier

import _ "embed"

// NewsletterTemplateID is the template routers/handlePostNewsletter sends on sign-up. It's
// SendGrid's id; Courier holds the same template under that slug (SendGrid's copy can't be
// imported: the key is dead).
const NewsletterTemplateID = "d-d9c9c4be63c74755b3512084c96e5da6"

// NewsletterGroup is the Courier unsubscribe group for newsletter mail. Courier fills
// {{unsubscribe}} and List-Unsubscribe for it, and /newsletter/unsubscribe suppresses in it.
const NewsletterGroup = "newsletter"

// Variables: title, body (HTML; newlines kept), action_button_url, email, and optionally
// action_button_text.
//
//go:embed templates/newsletter.html
var newsletterHTML string

// CourierGroups are the unsubscribe groups courier-sync puts into Courier.
var CourierGroups = []CourierGroup{
	{Slug: NewsletterGroup, Name: "HillviewTV newsletter", Kind: "bulk", Description: "New playlist and content notifications"},
}

// CourierTemplates are the templates courier-sync puts into Courier and publishes.
var CourierTemplates = []CourierTemplate{
	{Slug: NewsletterTemplateID, Name: "Newsletter", Subject: "{{title}}", HTML: newsletterHTML, Group: NewsletterGroup},
}
