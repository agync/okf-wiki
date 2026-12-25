package wiki

import (
	"encoding/json"
	"fmt"
	"net/url"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

// DefaultBase is the URL prefix the rendered wiki is served under.
const DefaultBase = "/wiki/"

// DefaultLang is the language the rendered pages declare when none is
// configured, so a bundle that says nothing reads as English.
const DefaultLang = "en"

// Brand holds the presentation identity of the rendered wiki.
type Brand struct {
	// Name is the wordmark. A trailing "." is split out and handed to the
	// template as BrandTail, which a theme may paint in its accent.
	Name string
	// Sub is the small label beside the wordmark, e.g. "wiki".
	Sub string
	// Title is the document <title> suffix, e.g. "Wiki".
	Title string
	// VersionTag is a freeform version label shown beside the wordmark, e.g.
	// "v1.2.3" or "nightly". Empty renders nothing.
	VersionTag string
	// NavLinks is a comma-separated list of "Label=URL" pairs for the header's
	// top navigation, for outbound destinations such as a repository or a
	// sibling site. Empty renders no links.
	NavLinks string
	// Sections is a comma-separated order list of "id:Title" pairs. Sections
	// not listed are appended, title-cased from their directory name.
	Sections string
}

// NavLink is one entry in the header's top navigation: a label and a target.
type NavLink struct {
	Label string
	URL   string
}

// parseNav parses "Label=URL,Label=URL" into header links. A part missing its
// label or its target is skipped, so a stray comma never renders an empty
// control. A label may not contain a comma; a target is split on the first "="
// so a query string survives.
func parseNav(s string) []NavLink {
	var out []NavLink
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		label, target, found := strings.Cut(part, "=")
		label = strings.TrimSpace(label)
		target = strings.TrimSpace(target)
		if !found || label == "" || target == "" {
			continue
		}
		out = append(out, NavLink{Label: label, URL: target})
	}
	return out
}

// Config is the resolved configuration for a render/serve run.
type Config struct {
	Content string // OKF bundle directory
	Out     string // output directory
	Base    string // URL prefix the wiki is served under (default "/wiki/")
	// Lang is the language the pages declare as their own, for a screen
	// reader and a read-aloud voice: a BCP-47 tag such as "de", or one with
	// a region such as "pt-BR". Empty declares DefaultLang.
	Lang      string
	Repo      string // repository root exposed at /repo/ (optional)
	VendorDir string // directory holding the mermaid bundle (optional)
	ThemeDir  string // theme override directory (optional)
	Brand     Brand
	// MultiSite treats Content as a tree of wikis rather than a single bundle:
	// each directory holding an index.md is rendered at its own path, and every
	// other directory is a group given a generated index of its children.
	MultiSite bool
	// InlineGraph embeds the graph catalogue in the graph page, so the view
	// needs no second request. That helps where a viewer blocks fetch of a
	// sibling file. The page carries the whole catalogue; a served site leaves
	// this off and fetches graph.json when the view opens.
	InlineGraph bool
	// Offline writes relative URLs for a folder opened without a server, such
	// as file://, and embeds the graph catalogue. Search data is written as
	// classic scripts, and pages with diagrams load the classic Mermaid runtime
	// from vendor/. The site root is named by a per-page <base>, so every asset
	// and page URL is relative to it.
	Offline bool
	// Bundle writes the source bundle as okf-bundle.zip and offers it from the
	// pages. It is off by default because the archive is a second copy of the
	// content in the output, so a deployment opts in rather than paying for it
	// unasked.
	Bundle bool
	// MCPURL advertises an MCP endpoint in rendered HTML, llms.txt, pages.json
	// and HTTP Link headers. Empty omits MCP discovery metadata.
	MCPURL string
}

// ValidateMCPURL normalizes an optional MCP endpoint reference for HTML href
// attributes, JSON manifests and RFC 8288 Link headers. It accepts an empty
// string, a clean root-relative path or an absolute http/https URL without
// credentials or a fragment.
func ValidateMCPURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	for _, r := range raw {
		if r <= 0x20 || r >= 0x7f || strings.ContainsRune("<>'\"\\`", r) {
			return "", fmt.Errorf("MCP URL %q contains an invalid character", raw)
		}
	}
	if strings.HasPrefix(raw, "/") {
		if strings.HasPrefix(raw, "//") {
			return "", fmt.Errorf("MCP URL %q must not be protocol-relative", raw)
		}
		u, err := url.Parse(raw)
		if err != nil {
			return "", fmt.Errorf("parse MCP URL %q: %w", raw, err)
		}
		if u.ForceQuery || strings.ContainsRune(raw, '?') || strings.ContainsRune(raw, '#') {
			return "", fmt.Errorf("MCP URL path %q must not contain a query or fragment", raw)
		}
		for _, seg := range strings.Split(u.Path, "/") {
			if seg == "." || seg == ".." {
				return "", fmt.Errorf("MCP URL path %q must not contain %q segments", raw, seg)
			}
		}
		return u.EscapedPath(), nil
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("parse MCP URL %q: %w", raw, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("MCP URL %q must be http, https or a root-relative path", raw)
	}
	if u.Host == "" {
		return "", fmt.Errorf("MCP URL %q has no host", raw)
	}
	if u.User != nil {
		return "", fmt.Errorf("MCP URL %q must not contain credentials", raw)
	}
	if strings.ContainsRune(raw, '#') {
		return "", fmt.Errorf("MCP URL %q must not contain a fragment", raw)
	}
	return u.String(), nil
}

// base returns the URL prefix, normalised to a leading and a trailing slash so
// callers can concatenate a relative path onto it.
func (c Config) base() string {
	if strings.TrimSpace(c.Base) == "" {
		return DefaultBase
	}
	b := c.Base
	if !strings.HasPrefix(b, "/") {
		b = "/" + b
	}
	if !strings.HasSuffix(b, "/") {
		b += "/"
	}
	return b
}

// lang returns the language the pages declare, normalised to the value that
// will be emitted, so the redirect and the pages it redirects to carry the
// same one.
func (c Config) lang() string {
	if strings.TrimSpace(c.Lang) == "" {
		return DefaultLang
	}
	return strings.TrimSpace(c.Lang)
}

// SiteDir returns the directory a render writes into, given the output root.
// The base is both the URL prefix and the on-disk path, so a rendered directory
// can be dropped behind any static file server unchanged: the pages are already
// where the links say they are.
func (c Config) SiteDir(out string) (string, error) {
	b := c.base()
	trimmed := strings.Trim(b, "/")
	if trimmed == "" {
		return out, nil
	}
	for _, seg := range strings.Split(trimmed, "/") {
		if seg == "." || seg == ".." {
			return "", fmt.Errorf("base %q must not contain %q segments", c.Base, seg)
		}
	}
	return filepath.Join(out, filepath.FromSlash(trimmed)), nil
}

// sectionSpec is a parsed entry from Brand.Sections.
type sectionSpec struct {
	ID    string
	Title string
}

// parseSections parses "id:Title,id2:Title2" into an ordered list.
func parseSections(s string) []sectionSpec {
	var out []sectionSpec
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, title, found := strings.Cut(part, ":")
		id = strings.TrimSpace(id)
		title = strings.TrimSpace(title)
		if id == "" {
			continue
		}
		if !found || title == "" {
			title = titleCase(id)
		}
		out = append(out, sectionSpec{ID: id, Title: title})
	}
	return out
}

// titleCase turns a directory name (hyphens/underscores) into a display title.
// The first letter of each word is upper-cased by rune, not by byte: a byte
// slice of a multi-byte character is not a character, and upper-casing one
// produces U+FFFD, so a section named "über" titled itself as a replacement
// character.
func titleCase(s string) string {
	s = strings.NewReplacer("-", " ", "_", " ").Replace(s)
	words := strings.Fields(s)
	for i, w := range words {
		if w == "" {
			continue
		}
		r, size := utf8.DecodeRuneInString(w)
		words[i] = strings.ToUpper(string(r)) + w[size:]
	}
	return strings.Join(words, " ")
}

// orderedSectionIDs merges the configured order with any directories present in
// the bundle, so an unlisted section always renders. The top-level section (id
// "") is always first and is not configurable: parseSections discards an empty
// id, so a configured top title never reaches this point.
func orderedSectionIDs(configured []sectionSpec, present []string) []sectionSpec {
	topTitle := "Overview"
	for _, s := range configured {
		if s.ID == "" {
			topTitle = s.Title
			break
		}
	}
	var out []sectionSpec
	seen := map[string]bool{"": true}
	out = append(out, sectionSpec{ID: "", Title: topTitle})

	for _, s := range configured {
		if s.ID == "" || seen[s.ID] {
			continue
		}
		seen[s.ID] = true
		out = append(out, s)
	}
	var extra []string
	for _, id := range present {
		if id == "" || seen[id] {
			continue
		}
		extra = append(extra, id)
	}
	sort.Strings(extra)
	for _, id := range extra {
		out = append(out, sectionSpec{ID: id, Title: titleCase(id)})
	}
	return out
}

func (b Brand) validate() error {
	if strings.TrimSpace(b.Name) == "" {
		return fmt.Errorf("brand name must not be empty")
	}
	return nil
}

// validateLang checks the shape of a declared language. The value reaches an
// attribute, so one carrying a space or a quote is either ignored by the
// browser or ends the tag, and a tag never begins with a hyphen or a digit.
// Refusing it beats emitting an element that reads as English whatever was
// asked for.
func validateLang(lang string) error {
	lang = strings.TrimSpace(lang)
	if lang == "" {
		return nil
	}
	for i, r := range lang {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z':
		case i > 0 && r >= '0' && r <= '9', i > 0 && r == '-':
		default:
			return fmt.Errorf("language %q is not a language tag: use letters, digits and hyphens, such as de or pt-BR", lang)
		}
	}
	return nil
}

// resolvedManifest is the theme.json written into the output, so a published
// site records the theme it was rendered with.
type resolvedManifest struct {
	Name        string                  `json:"name"`
	Version     string                  `json:"version"`
	Description string                  `json:"description,omitempty"`
	Source      string                  `json:"source,omitempty"`
	Assets      map[string]themeAsset   `json:"assets"`
	Slots       map[string]resolvedSlot `json:"slots,omitempty"`
	Base        string                  `json:"base"`
	RenderedBy  string                  `json:"renderedBy"`
}

type resolvedSlot struct {
	Bytes int `json:"bytes"`
}

// describe renders the resolved manifest for the output directory. A theme
// read from disk is reported as "override", never by its path, so the manifest
// does not leak a host directory into a published site.
func (t *Theme) describe(base string) ([]byte, error) {
	assets := map[string]themeAsset{}
	for _, f := range t.files {
		assets[f.Path] = themeAsset{Mode: modeReplace}
	}
	slots := map[string]resolvedSlot{}
	for name, text := range t.slotText {
		slots[name] = resolvedSlot{Bytes: len(text)}
	}
	m := resolvedManifest{
		Name:        t.Name,
		Version:     t.Version,
		Description: t.Description,
		Assets:      assets,
		Base:        base,
		RenderedBy:  "okf-wiki",
	}
	if t.Source != "embedded" {
		m.Source = "override"
	}
	if len(slots) > 0 {
		m.Slots = slots
	}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}
