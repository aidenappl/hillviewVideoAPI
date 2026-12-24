package emails

// Brand adds HillviewTV's look to a generic-template send: the sun mark, the name and
// colours from the mark (its blue, darkened so white button text reads; the mark's own blue
// on dark cards with dark text). data's own keys win.
func Brand(data map[string]any) map[string]any {
	out := map[string]any{
		"logo_url":               "https://hillview.tv/assets/favicons/apple-touch-icon.png",
		"logo_width":             48,
		"logo_height":            48,
		"logo_alt":               "HillviewTV",
		"logo_href":              "https://hillview.tv",
		"company_name":           "HillviewTV",
		"brand_color":            "#1f6fd6",
		"button_text_color":      "#ffffff",
		"dark_brand_color":       "#3589ff",
		"dark_button_text_color": "#0b1220",
		"link_color":             "#1f6fd6",
		"dark_link_color":        "#6aa8ff",
	}
	for k, v := range data {
		out[k] = v
	}
	return out
}
