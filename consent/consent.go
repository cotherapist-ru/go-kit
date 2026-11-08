// Package consent renders a cookie banner and legal links for public Go pages.
// Copy lives in the service YAML. The counter id is not part of that file:
// pass MetrikaID separately so an empty or non-numeric value leaves analytics off.
package consent

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"strings"

	"gopkg.in/yaml.v3"
)

// Link is a footer document with a resolved href.
type Link struct {
	Title string
	Href  string
}

// Site is the validated banner copy and legal documents.
type Site struct {
	message     string
	policyLabel string
	policyPath  string
	accept      string
	documents   []linkRef
}

type linkRef struct {
	title string
	ref   string
}

type rawSite struct {
	Banner struct {
		Message     string `yaml:"message"`
		PolicyLabel string `yaml:"policy_label"`
		PolicyPath  string `yaml:"policy_path"`
		Accept      string `yaml:"accept"`
	} `yaml:"banner"`
	Documents []struct {
		Title string `yaml:"title"`
		Path  string `yaml:"path"`
	} `yaml:"documents"`
}

// Parse decodes service YAML into a Site.
// Paths must be absolute http(s) URLs or start with a single slash.
// Empty fields, javascript:, data: and protocol-relative URLs are rejected.
func Parse(data []byte) (Site, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var raw rawSite
	if err := dec.Decode(&raw); err != nil {
		return Site{}, fmt.Errorf("consent: parse yaml: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return Site{}, errors.New("consent: yaml must contain a single document")
		}
		return Site{}, fmt.Errorf("consent: parse yaml: %w", err)
	}

	message, err := required("banner.message", raw.Banner.Message)
	if err != nil {
		return Site{}, err
	}
	label, err := required("banner.policy_label", raw.Banner.PolicyLabel)
	if err != nil {
		return Site{}, err
	}
	policyPath, err := normalizeRef("banner.policy_path", raw.Banner.PolicyPath)
	if err != nil {
		return Site{}, err
	}
	accept, err := required("banner.accept", raw.Banner.Accept)
	if err != nil {
		return Site{}, err
	}
	if len(raw.Documents) == 0 {
		return Site{}, errors.New("consent: documents are empty")
	}
	docs := make([]linkRef, 0, len(raw.Documents))
	for i, doc := range raw.Documents {
		title, err := required(fmt.Sprintf("documents[%d].title", i), doc.Title)
		if err != nil {
			return Site{}, err
		}
		ref, err := normalizeRef(fmt.Sprintf("documents[%d].path", i), doc.Path)
		if err != nil {
			return Site{}, err
		}
		docs = append(docs, linkRef{title: title, ref: ref})
	}
	return Site{
		message:     message,
		policyLabel: label,
		policyPath:  policyPath,
		accept:      accept,
		documents:   docs,
	}, nil
}

// Load reads YAML from path and parses it.
func Load(path string) (Site, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Site{}, fmt.Errorf("consent: read yaml: %w", err)
	}
	return Parse(data)
}

// Links resolves document hrefs against baseURL.
// A path that starts with / is joined to baseURL. An absolute http(s) URL is kept.
func (s Site) Links(baseURL string) ([]Link, error) {
	links := make([]Link, 0, len(s.documents))
	for _, doc := range s.documents {
		href, err := joinBase(baseURL, doc.ref)
		if err != nil {
			return nil, err
		}
		links = append(links, Link{Title: doc.title, Href: href})
	}
	return links, nil
}

func required(field, value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", fmt.Errorf("consent: %s is empty", field)
	}
	return value, nil
}

func normalizeRef(field, ref string) (string, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return "", fmt.Errorf("consent: %s is empty", field)
	}
	if strings.ContainsAny(ref, " \t\r\n\\") || strings.ContainsFunc(ref, isControl) {
		return "", fmt.Errorf("consent: %s is invalid: %q", field, ref)
	}
	lower := strings.ToLower(ref)
	if strings.HasPrefix(lower, "javascript:") || strings.HasPrefix(lower, "data:") || strings.HasPrefix(ref, "//") {
		return "", fmt.Errorf("consent: %s is rejected: %q", field, ref)
	}
	parsed, err := url.Parse(ref)
	if err != nil {
		return "", fmt.Errorf("consent: %s is invalid: %w", field, err)
	}
	if parsed.IsAbs() || parsed.Host != "" || parsed.Scheme != "" {
		scheme := strings.ToLower(parsed.Scheme)
		if (scheme != "http" && scheme != "https") || parsed.Host == "" {
			return "", fmt.Errorf("consent: %s is rejected: %q", field, ref)
		}
		return ref, nil
	}
	if !strings.HasPrefix(ref, "/") {
		return "", fmt.Errorf("consent: %s must start with / or be an absolute http(s) URL: %q", field, ref)
	}
	return ref, nil
}

func isControl(r rune) bool {
	return r < 0x20 || r == 0x7f
}

func joinBase(baseURL, ref string) (string, error) {
	parsedRef, err := url.Parse(ref)
	if err != nil {
		return "", fmt.Errorf("consent: invalid href %q", ref)
	}
	if parsedRef.IsAbs() {
		return ref, nil
	}
	base, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil || base.Scheme == "" || base.Host == "" || (base.Scheme != "http" && base.Scheme != "https") {
		return "", fmt.Errorf("consent: invalid base URL %q", baseURL)
	}
	base.Path = path.Join(base.Path, parsedRef.Path)
	if !strings.HasPrefix(base.Path, "/") {
		base.Path = "/" + base.Path
	}
	if parsedRef.RawQuery != "" {
		base.RawQuery = parsedRef.RawQuery
	}
	if parsedRef.Fragment != "" {
		base.Fragment = parsedRef.Fragment
	}
	return base.String(), nil
}
