package consent

import (
	"html/template"
	"strings"
)

// MetrikaID returns a numeric Yandex Metrika counter id.
// An empty or non-numeric value disables the counter.
func MetrikaID(raw string) string {
	id := strings.TrimSpace(raw)
	if id == "" {
		return ""
	}
	for _, r := range id {
		if r < '0' || r > '9' {
			return ""
		}
	}
	return id
}

var bannerTmpl = template.Must(template.New("banner").Parse(
	`<div class="cookie-consent-banner"{{if .MetrikaID}} data-cookie-consent-metrika-id="{{.MetrikaID}}"{{end}} role="region" aria-label="{{.Aria}}" aria-live="polite">` +
		`<div class="cookie-consent-banner__content">` +
		`<p class="cookie-consent-banner__text">` +
		`{{.Message}} <a class="cookie-consent-banner__link" href="{{.Href}}">{{.Label}}</a>.` +
		`</p>` +
		`<button type="button" class="button is-primary cookie-consent-banner__button" data-cookie-consent-accept>{{.Accept}}</button>` +
		`</div>` +
		`</div>`,
))

type bannerData struct {
	Message   string
	Label     string
	Href      string
	Accept    string
	Aria      string
	MetrikaID string
}

// BannerHTML renders the cookie banner. Text and the policy href are escaped.
// data-cookie-consent-metrika-id is set only when metrikaID is numeric.
// The markup does not load the Metrika script; cookie-consent.js does that after consent.
func (s Site) BannerHTML(baseURL, metrikaID string) (template.HTML, error) {
	href, err := joinBase(baseURL, s.policyPath)
	if err != nil {
		return "", err
	}
	var buf strings.Builder
	data := bannerData{
		Message:   s.message,
		Label:     s.policyLabel,
		Href:      href,
		Accept:    s.accept,
		Aria:      ariaLabel(s.message, s.policyLabel),
		MetrikaID: MetrikaID(metrikaID),
	}
	if err := bannerTmpl.Execute(&buf, data); err != nil {
		return "", err
	}
	return template.HTML(buf.String()), nil
}

func ariaLabel(message, label string) string {
	aria := strings.TrimSpace(message + " " + label)
	if !strings.HasSuffix(aria, ".") {
		aria += "."
	}
	return aria
}
