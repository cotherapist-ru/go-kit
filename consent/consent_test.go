package consent

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sampleYAML = `
banner:
  message: "Мы используем cookie для работы сайта. Аналитика включается после согласия. Подробнее — в нашей"
  policy_label: "политике cookie"
  policy_path: "/cookies"
  accept: "Принять"
documents:
  - title: "Политика обработки персональных данных"
    path: "/privacy"
  - title: "Пользовательское соглашение"
    path: "/terms"
  - title: "Соглашение об использовании cookie"
    path: "/cookies"
`

func TestParseAndLinks(t *testing.T) {
	site, err := Parse([]byte(sampleYAML))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	links, err := site.Links("https://copsy.ru/")
	if err != nil {
		t.Fatalf("links: %v", err)
	}
	want := []Link{
		{Title: "Политика обработки персональных данных", Href: "https://copsy.ru/privacy"},
		{Title: "Пользовательское соглашение", Href: "https://copsy.ru/terms"},
		{Title: "Соглашение об использовании cookie", Href: "https://copsy.ru/cookies"},
	}
	if len(links) != len(want) {
		t.Fatalf("links=%v", links)
	}
	for i := range want {
		if links[i] != want[i] {
			t.Fatalf("link[%d]=%+v want %+v", i, links[i], want[i])
		}
	}
}

func TestLinksKeepAbsoluteURL(t *testing.T) {
	site, err := Parse([]byte(`
banner:
  message: "Текст"
  policy_label: "политике"
  policy_path: "https://example.com/cookies"
  accept: "Ок"
documents:
  - title: "Внешняя политика"
    path: "https://cdn.example/privacy"
`))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	links, err := site.Links("https://copsy.ru")
	if err != nil {
		t.Fatalf("links: %v", err)
	}
	if links[0].Href != "https://cdn.example/privacy" {
		t.Fatalf("href=%q", links[0].Href)
	}
	html, err := site.BannerHTML("https://ignored.example", "")
	if err != nil {
		t.Fatalf("banner: %v", err)
	}
	if !strings.Contains(string(html), `href="https://example.com/cookies"`) {
		t.Fatalf("banner=%s", html)
	}
}

func TestParseRejectsUnsafeHref(t *testing.T) {
	cases := []string{
		"javascript:alert(1)",
		"JavaScript:alert(1)",
		"data:text/html,hi",
		"//evil.example/cookies",
		"",
		"privacy",
		"http://",
		"file:///etc/passwd",
		"/cookies extra",
	}
	for _, ref := range cases {
		t.Run(ref, func(t *testing.T) {
			raw := strings.Replace(sampleYAML, `path: "/cookies"`, `path: "`+ref+`"`, 1)
			if _, err := Parse([]byte(raw)); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestParseRejectsEmptyFields(t *testing.T) {
	cases := map[string]string{
		"message":      strings.Replace(sampleYAML, `Мы используем cookie для работы сайта. Аналитика включается после согласия. Подробнее — в нашей`, "   ", 1),
		"policy_label": strings.Replace(sampleYAML, `политике cookie`, "", 1),
		"accept":       strings.Replace(sampleYAML, `Принять`, "", 1),
		"title":        strings.Replace(sampleYAML, `Политика обработки персональных данных`, " ", 1),
		"no documents": "banner:\n  message: Текст\n  policy_label: политике\n  policy_path: /cookies\n  accept: Ок\ndocuments: []\n",
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse([]byte(raw)); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestLinksRejectBadBase(t *testing.T) {
	site, err := Parse([]byte(sampleYAML))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	for _, base := range []string{"", "javascript:alert(1)", "//copsy.ru", "copsy.ru"} {
		if _, err := site.Links(base); err == nil {
			t.Fatalf("base %q accepted", base)
		}
		if _, err := site.BannerHTML(base, "1"); err == nil {
			t.Fatalf("banner base %q accepted", base)
		}
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "legal.yaml")
	if err := os.WriteFile(path, []byte(sampleYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	site, err := Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	links, err := site.Links("http://localhost:3000")
	if err != nil {
		t.Fatal(err)
	}
	if links[0].Href != "http://localhost:3000/privacy" {
		t.Fatalf("href=%q", links[0].Href)
	}
}

func TestMetrikaID(t *testing.T) {
	cases := map[string]string{
		"":                     "",
		"   ":                  "",
		" 111037132 ":          "111037132",
		"https://evil.example": "",
		"111 037":              "",
		"111abc":               "",
	}
	for raw, want := range cases {
		if got := MetrikaID(raw); got != want {
			t.Fatalf("MetrikaID(%q)=%q want %q", raw, got, want)
		}
	}
}

func TestBannerHTML(t *testing.T) {
	site, err := Parse([]byte(`
banner:
  message: 'Мы <script>alert(1)</script> "cookie"'
  policy_label: 'политике <cookie>'
  policy_path: /cookies
  accept: 'Принять'
documents:
  - title: Политика
    path: /privacy
`))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	html, err := site.BannerHTML("https://copsy.ru", "111037132")
	if err != nil {
		t.Fatalf("banner: %v", err)
	}
	body := string(html)
	if strings.Contains(body, "<script>") || strings.Contains(body, "mc.yandex.ru") || strings.Contains(body, "tag.js") {
		t.Fatalf("banner leaked markup or metrika url: %s", body)
	}
	for _, part := range []string{
		`Мы &lt;script&gt;alert(1)&lt;/script&gt;`,
		`политике &lt;cookie&gt;`,
		`href="https://copsy.ru/cookies"`,
		`data-cookie-consent-metrika-id="111037132"`,
		`data-cookie-consent-accept`,
		`cookie-consent-banner__button`,
		`>Принять</button>`,
	} {
		if !strings.Contains(body, part) {
			t.Fatalf("banner missing %q: %s", part, body)
		}
	}

	plain, err := site.BannerHTML("https://copsy.ru", "not-a-counter")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(plain), "data-cookie-consent-metrika-id") {
		t.Fatalf("invalid id leaked into banner: %s", plain)
	}
	if strings.Contains(string(plain), "mc.yandex.ru") || strings.Contains(string(plain), "tag.js") {
		t.Fatalf("banner contains metrika url: %s", plain)
	}
	if strings.Contains(body, "data-controller") || strings.Contains(string(plain), "data-controller") {
		t.Fatal("banner still uses a Stimulus controller")
	}
}

func TestLinksJoinBasePathAndQuery(t *testing.T) {
	site, err := Parse([]byte(`
banner:
  message: Текст
  policy_label: политике
  policy_path: /cookies?lang=ru
  accept: Ок
documents:
  - title: Политика
    path: /privacy
`))
	if err != nil {
		t.Fatal(err)
	}
	links, err := site.Links("https://copsy.ru/app/")
	if err != nil {
		t.Fatal(err)
	}
	if links[0].Href != "https://copsy.ru/app/privacy" {
		t.Fatalf("href=%q", links[0].Href)
	}
	html, err := site.BannerHTML("https://copsy.ru/app/", "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(html), `href="https://copsy.ru/app/cookies?lang=ru"`) {
		t.Fatalf("banner=%s", html)
	}
}

func TestScriptHandler(t *testing.T) {
	if ScriptPath != "/assets/cookie-consent.js" {
		t.Fatalf("path=%s", ScriptPath)
	}
	rec := httptest.NewRecorder()
	Script().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, ScriptPath, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/javascript; charset=utf-8" {
		t.Fatalf("content-type=%q", ct)
	}
	body := rec.Body.String()
	for _, part := range []string{
		`cookie_consent_accepted`,
		`https://mc.yandex.ru/metrika/tag.js?id=`,
		`accurateTrackBounce: true`,
		`trackLinks: true`,
		`data-cookie-consent-metrika-id`,
	} {
		if !strings.Contains(body, part) {
			t.Fatalf("script missing %q", part)
		}
	}
	if strings.Contains(body, "stimulus") || strings.Contains(body, "data-controller") {
		t.Fatal("script still depends on Stimulus")
	}

	post := httptest.NewRecorder()
	Script().ServeHTTP(post, httptest.NewRequest(http.MethodPost, ScriptPath, nil))
	if post.Code != http.StatusMethodNotAllowed {
		t.Fatalf("post status=%d", post.Code)
	}
}
