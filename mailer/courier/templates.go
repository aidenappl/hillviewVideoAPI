package courier

// GenericTemplate is the template every HillviewTV email sends: the hillview org's
// template `generic` in Courier (courier-api starters/generic). The app has no template of
// that slug, so Courier resolves the org's. Its variables are in that starter's README;
// mailer.Brand sets the HillviewTV look.
const GenericTemplate = "generic"

// NewsletterGroup is the Courier unsubscribe group for newsletter mail. Courier fills
// {{unsubscribe}} and List-Unsubscribe for it, and /newsletter/unsubscribe suppresses in it.
const NewsletterGroup = "newsletter"

// CourierGroups are the unsubscribe groups courier-sync puts into Courier.
var CourierGroups = []CourierGroup{
	{Slug: NewsletterGroup, Name: "HillviewTV newsletter", Kind: "bulk", Description: "New playlist and content notifications"},
}
