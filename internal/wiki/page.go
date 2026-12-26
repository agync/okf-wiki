package wiki

import (
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"net/url"
	"path"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// shellData is the template payload for a rendered page. It is the contract
// between the renderer and a theme: a theme's template.html may rely on any of
// these fields, and the renderer promises all of them are populated.
type shellData struct {
	Title string
	// Kicker is an eyebrow label above the title, empty on ordinary pages.
	// Only synthetic pages set it today; a theme renders nothing when unset.
	Kicker string
	// TitleHTML is trusted H1 markup replacing Title when set. Ordinary
	// pages never set it; their title stays escaped text.
	TitleHTML template.HTML
	// TitleLong is true when the title runs past titleLongMin runes, so a
	// theme can set it a display step smaller.
	TitleLong bool
	// Description is the page summary for the meta description: the
	// frontmatter description, else the first body paragraph, else the title.
	// It is never empty.
	Description string
	// Lead is the paragraph under the title: the frontmatter description,
	// empty when there is none or when it only repeats the title.
	Lead         string
	Version      string
	GeneratedAt  string
	AssetVersion string
	BrandName    string
	BrandTail    string
	BrandSub     string
	BrandTitle   string
	// VersionTag is a freeform version label beside the wordmark, empty when
	// none is configured.
	VersionTag   string
	ThemeName    string
	ThemeVersion string
	// Base is the URL prefix every asset and page link hangs off, with a
	// trailing slash. It is absolute online. Offline it is relative to the
	// page's <base>: "./" at the render root and the wiki's path under the tree
	// for a wiki page.
	Base string
	// HomeHref is the brand anchor's target. It is Base for a single bundle and
	// the tree base for a page of a multi-site tree, so the brand means the
	// deployment home and works from any depth. It falls back to Base whenever
	// no tree base is set. Offline it names index.html, since a file://
	// directory URL opens a listing rather than the home page.
	HomeHref string
	// DocBase is the relative path from this page to the render root, used as
	// the document <base> in offline mode. Empty online, where Base is
	// absolute.
	DocBase string
	// PageHref is this page's own path under the render root, used for
	// fragment links that must resolve to the page rather than to the <base>
	// root. Empty online.
	PageHref string
	// Lang is the language the page declares on the <html> element, for a
	// screen reader and a read-aloud voice: a subtag such as "de", or a tag
	// with a region such as "pt-BR". It is DefaultLang when none is
	// configured.
	Lang string
	// SearchBase is the URL prefix the search index is fetched from. It equals
	// Base for a single bundle. In a multi-site tree it is the tree base, since
	// one index there spans every wiki. The page carries it as
	// window.__WIKI_SEARCH; the client falls back to Base when it is unset.
	SearchBase string
	// GraphBase is the URL prefix the graph catalogue is fetched from. Like
	// SearchBase it is the tree base in a multi-site tree, where one aggregate
	// graph spans every wiki, and Base otherwise.
	GraphBase string
	// GraphHref is the graph page's URL: GraphBase plus graph.html, with a
	// site query when the page belongs to a wiki of a multi-site tree.
	GraphHref string
	// DigestHref is the digest page's URL beside the graph view.
	DigestHref string
	// DigestPage marks the digest view itself.
	DigestPage bool
	// BundleHref is this wiki's archive, at its own base beside its pages.
	// Empty on a group index or the tree's graph view, which have no bundle of
	// their own.
	BundleHref string
	// MarkdownHref is the page's Markdown source beside the rendered HTML,
	// empty on synthetic pages.
	MarkdownHref string
	// LLMSHref and ManifestHref locate this wiki's (or the tree root's)
	// discovery files.
	LLMSHref     string
	ManifestHref string
	// MCPHref is the configured MCP endpoint URL, empty when none is set or
	// the render is offline.
	MCPHref string
	// GraphPage marks the graph view itself, so a theme can widen the column
	// and mark the header control as current.
	GraphPage bool
	// Offline is true when the page was written for opening without a server.
	// The search client reads it to load its data from script files instead of
	// fetching JSON.
	Offline bool
	// HasMermaid is true when this page carries a diagram. diagrams.js loads
	// the runtime itself, so it is for a theme template that wants to know.
	HasMermaid bool
	// HasCharts is true when this page carries a chart, so the chart client is
	// only sent to the pages that need it.
	HasCharts bool
	// HasGalleries is true when this page carries a gallery, so the gallery
	// client is only sent to the pages that need it.
	HasGalleries bool
	Breadcrumb   template.HTML
	Nav          template.HTML
	// TopNav is the header's links, in the order they were configured.
	TopNav template.HTML
	// TopNavInternal and TopNavExternal are those same links split by kind, for
	// the drawer, which puts the in-wiki ones first and labels the rest.
	TopNavInternal template.HTML
	TopNavExternal template.HTML
	Meta           template.HTML
	TOC            template.HTML
	// TOCList is the same entries as TOC as a bare list, for the sidebar
	// column and the dropdown panel. TOC keeps the details element for
	// themes that place it in the body.
	TOCList template.HTML
	// PrevNext is the previous/next cards for the section, empty when the
	// page stands alone in it.
	PrevNext template.HTML
	// Connections is the page's static backlink and local-graph panel, empty on
	// synthetic pages.
	Connections template.HTML
	Body        template.HTML
	QuickJSON   template.JS
	// Slots holds the theme's named fragments, reachable as {{.Slot "name"}}.
	Slots map[string]template.HTML
}

// Slot returns a named template slot, or empty when the theme leaves it unset.
// A theme uses this to inject a stylesheet or a script without owning the
// whole shell.
func (d shellData) Slot(name string) template.HTML { return d.Slots[name] }

// graphBase returns the URL prefix the graph catalogue is fetched from: the
// render's own base for a single bundle, and the tree base for a wiki or group
// of a multi-site tree, where one aggregate catalogue spans every wiki.
func (r *Renderer) graphBase() string {
	if r.cfg.Offline {
		return "./"
	}
	if r.treeBase != "" {
		return r.treeBase
	}
	return r.cfg.base()
}

// graphHref is the header's link to the graph view. A page of a multi-site tree
// opens the aggregate scoped to its own wiki, so a reader arriving from a wiki
// does not have to find that wiki again in the tree-wide graph. The tree index,
// group indexes and the single-bundle view keep the unscoped link.
func (r *Renderer) graphHref() string {
	href := r.graphBase() + "graph.html"
	if r.treeBase == "" || r.siteRel == "" || r.groupIndex || r.graphPage {
		return href
	}
	return href + "?site=" + url.QueryEscape(r.siteRel)
}

// urlBase returns the prefix asset and page URLs hang off. Online it is the
// render's absolute base. Offline it is relative to the page's <base>, the
// render root: "./" at the root and for a group index, and the wiki's path under
// the tree for a wiki page.
func (r *Renderer) urlBase() string {
	if !r.cfg.Offline {
		return r.cfg.base()
	}
	if r.groupIndex || r.siteRel == "" {
		return "./"
	}
	return r.siteRel + "/"
}

// siteHomeURL names a node's home page. Online that is the node directory,
// which a static server resolves to index.html. Offline it names index.html
// directly, because a file:// directory URL opens a listing.
func (r *Renderer) siteHomeURL(rel string) string {
	if r.cfg.Offline {
		if rel == "" {
			return "./index.html"
		}
		return path.Join(rel, "index.html")
	}
	root := r.treeBase
	if root == "" {
		root = r.cfg.base()
	}
	return siteBase(root, rel)
}

// pagePath is the page's path under the render root, without a leading slash.
// A group index is written as <dir>/index.html, every other page as its slug
// plus .html.
func (r *Renderer) pagePath(p Page) string {
	if r.groupIndex {
		return path.Join(r.siteRel, "index.html")
	}
	return path.Join(r.siteRel, p.Slug+".html")
}

// docBase is the relative path from a page to the render root, suitable for a
// <base> element. It is empty online.
func (r *Renderer) docBase(p Page) string {
	if !r.cfg.Offline {
		return ""
	}
	dir := path.Dir(r.pagePath(p))
	if dir == "." {
		return "./"
	}
	return strings.Repeat("../", strings.Count(dir, "/")+1)
}

// rewriteFragments rewrites same-page fragment links to name the page
// explicitly. A <base> element otherwise resolves href="#part" against the base
// root, not the current page. Script and style content is left alone, as are
// attributes such as data-href and SVG use references. It is a no-op online.
func rewriteFragments(markup, pageHref string) string {
	if pageHref == "" {
		return markup
	}
	escaped := template.HTMLEscapeString(pageHref)
	var b strings.Builder
	for pos := 0; pos < len(markup); {
		script := indexFold(markup[pos:], "<script")
		style := indexFold(markup[pos:], "<style")
		next := -1
		closeTag := ""
		switch {
		case script >= 0 && (style < 0 || script < style):
			next = pos + script
			closeTag = "</script>"
		case style >= 0:
			next = pos + style
			closeTag = "</style>"
		}
		if next < 0 {
			b.WriteString(rewriteHrefFragments(markup[pos:], escaped))
			break
		}
		b.WriteString(rewriteHrefFragments(markup[pos:next], escaped))
		end := indexFold(markup[next:], closeTag)
		if end < 0 {
			b.WriteString(markup[next:])
			break
		}
		end += next + len(closeTag)
		b.WriteString(markup[next:end])
		pos = end
	}
	return b.String()
}

// indexFold finds an HTML tag name without assuming the author's case.
func indexFold(s, tag string) int {
	for i := 0; i+len(tag) <= len(s); i++ {
		if s[i] == '<' && strings.EqualFold(s[i:i+len(tag)], tag) {
			return i
		}
	}
	return -1
}

func rewriteHrefFragments(markup, pageHref string) string {
	var b strings.Builder
	for len(markup) > 0 {
		i := anchorIndex(markup)
		if i < 0 {
			b.WriteString(markup)
			break
		}
		b.WriteString(markup[:i])
		end := scanTagEnd(markup[i:])
		if end < 0 {
			b.WriteString(markup[i:])
			break
		}
		tag := markup[i : i+end]
		b.WriteString(rewriteTagHref(tag, pageHref))
		markup = markup[i+end:]
	}
	return b.String()
}

// anchorIndex finds the next a or area start tag, not an element whose name
// merely starts with "a" such as abbr.
func anchorIndex(s string) int {
	for i := 0; i < len(s); i++ {
		if s[i] != '<' {
			continue
		}
		if i+2 <= len(s) && strings.EqualFold(s[i:i+2], "<a") &&
			(i+2 == len(s) || !isTagNameChar(s[i+2])) {
			return i
		}
		if i+5 <= len(s) && strings.EqualFold(s[i:i+5], "<area") &&
			(i+5 == len(s) || !isTagNameChar(s[i+5])) {
			return i
		}
	}
	return -1
}

func isTagNameChar(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' ||
		b >= '0' && b <= '9' || b == '-' || b == ':'
}

func isHTMLSpace(b byte) bool {
	switch b {
	case ' ', '\t', '\n', '\r', '\f':
		return true
	}
	return false
}

// scanTagEnd returns the index just past a start tag's closing >, ignoring a >
// inside a quoted attribute value.
func scanTagEnd(s string) int {
	quote := byte(0)
	for i := 1; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '\'' || c == '"' {
			quote = c
			continue
		}
		if c == '>' {
			return i + 1
		}
	}
	return -1
}

// rewriteTagHref rewrites an href whose value starts with #. The value may be
// quoted or unquoted, and the attribute name may be any case.
func rewriteTagHref(tag, pageHref string) string {
	start, end, ok := hrefValueSpan(tag)
	if !ok || start >= end || tag[start] != '#' {
		return tag
	}
	return tag[:start] + pageHref + tag[start:end] + tag[end:]
}

// hrefValueSpan returns the byte span of the href attribute's value, without
// its quotes. It walks attributes rather than matching a pattern, so a > inside
// an earlier quoted value and an unquoted value are both handled.
func hrefValueSpan(tag string) (int, int, bool) {
	i := 1
	for i < len(tag) && !isHTMLSpace(tag[i]) && tag[i] != '>' && tag[i] != '/' {
		i++
	}
	for i < len(tag) {
		for i < len(tag) && isHTMLSpace(tag[i]) {
			i++
		}
		if i >= len(tag) || tag[i] == '>' || tag[i] == '/' {
			break
		}
		nameStart := i
		for i < len(tag) && !isHTMLSpace(tag[i]) && tag[i] != '=' && tag[i] != '>' && tag[i] != '/' {
			i++
		}
		name := tag[nameStart:i]
		for i < len(tag) && isHTMLSpace(tag[i]) {
			i++
		}
		if i >= len(tag) || tag[i] != '=' {
			continue
		}
		i++
		for i < len(tag) && isHTMLSpace(tag[i]) {
			i++
		}
		if i >= len(tag) {
			break
		}
		var start, end int
		if tag[i] == '"' || tag[i] == '\'' {
			quote := tag[i]
			i++
			start = i
			for i < len(tag) && tag[i] != quote {
				i++
			}
			end = i
			if i < len(tag) {
				i++
			}
		} else {
			start = i
			for i < len(tag) && !isHTMLSpace(tag[i]) && tag[i] != '>' {
				i++
			}
			end = i
		}
		if strings.EqualFold(name, "href") {
			return start, end, true
		}
	}
	return 0, 0, false
}

// RenderPage wraps a page body in the themed site shell. A template that parses
// but then fails against the data, on a field that does not exist or a method
// that panics, is a configuration error like a template that does not parse, so
// it fails the render rather than shipping a page whose body is the error text.
func (r *Renderer) RenderPage(p Page) (string, error) {
	title := p.Title
	if title == "" {
		title = p.Slug
	}

	lead := pageLead(p.Description, title)
	description := strings.TrimSpace(p.Description)
	if description == "" {
		description = firstParagraphText(stripLeadingH1(p.Body, title), metaDescriptionMax)
	}
	if description == "" {
		description = title
	}

	name, tail := splitWordmark(r.cfg.Brand.Name)
	base := r.urlBase()
	// A single bundle's index sits at its own base, so that is the default. A
	// wiki or group of a tree is told the tree base instead, where the one
	// aggregate index lives.
	searchBase := r.searchBase
	if r.cfg.Offline {
		searchBase = "./"
	} else if searchBase == "" {
		searchBase = base
	}
	// The brand points at the deployment home: the page's own base for a single
	// bundle, the tree base for a wiki or group of a tree. Offline it names
	// index.html, since a directory URL is a listing on file://.
	homeHref := r.siteHomeURL("")
	graphBase := r.graphBase()
	pageHref := ""
	docBase := ""
	if r.cfg.Offline {
		pageHref = r.pagePath(p)
		docBase = r.docBase(p)
	}
	// A group index and the tree's graph view have no archive to point at, so
	// they carry no control rather than a link to a file that is not there.
	bundleHref := ""
	if r.cfg.Bundle && !r.groupIndex && !r.noBundle {
		bundleHref = base + bundleName
	}
	// A synthetic page has no file in the bundle, so there is nothing to
	// download; a real one points at the source the render copied beside it.
	markdown := ""
	if !p.Synthetic {
		markdown = base + encodeURIPath(p.Slug) + ".md"
	}
	data := shellData{
		Title:          title,
		Kicker:         p.Kicker,
		TitleHTML:      template.HTML(p.TitleHTML),
		TitleLong:      utf8.RuneCountInString(title) > titleLongMin,
		Description:    description,
		Lead:           lead,
		Version:        r.Version(),
		GeneratedAt:    r.GeneratedAt(),
		AssetVersion:   r.AssetVersion(),
		BrandName:      name,
		BrandTail:      tail,
		BrandSub:       r.cfg.Brand.Sub,
		BrandTitle:     r.cfg.Brand.Title,
		VersionTag:     r.cfg.Brand.VersionTag,
		ThemeName:      r.theme.Name,
		ThemeVersion:   r.theme.Version,
		Base:           base,
		HomeHref:       homeHref,
		DocBase:        docBase,
		PageHref:       pageHref,
		Lang:           r.cfg.lang(),
		SearchBase:     searchBase,
		GraphBase:      graphBase,
		GraphHref:      r.graphHref(),
		DigestHref:     r.urlBase() + "digest.html",
		DigestPage:     r.digestPage,
		BundleHref:     bundleHref,
		MarkdownHref:   markdown,
		LLMSHref:       base + "llms.txt",
		ManifestHref:   base + "pages.json",
		MCPHref:        r.activeMCPURL(),
		GraphPage:      r.graphPage,
		Offline:        r.cfg.Offline,
		HasMermaid:     strings.Contains(p.Body, `<pre class="mermaid">`),
		HasCharts:      strings.Contains(p.Body, chartMarker),
		HasGalleries:   p.hasGallery,
		Breadcrumb:     template.HTML(r.breadcrumbHTML(p)),
		Nav:            template.HTML(r.sidebarHTML(p.Section, p.Slug)),
		TopNav:         template.HTML(r.topNavHTML()),
		TopNavInternal: template.HTML(r.topNavMatching(false)),
		TopNavExternal: template.HTML(r.topNavMatching(true)),
		Meta:           template.HTML(r.buildMeta(p, markdown)),
		TOC:            template.HTML(buildTOC(p)),
		TOCList:        template.HTML(buildTOCList(p)),
		PrevNext:       template.HTML(r.prevNextHTML(p)),
		Connections:    template.HTML(r.connectionsHTML(p)),
		Body:           template.HTML(stripLeadingH1(p.Body, title)),
		QuickJSON:      template.JS(r.quickLinksJSON()),
		Slots:          r.slots(),
	}

	var b strings.Builder
	if err := r.theme.Template().Execute(&b, data); err != nil {
		return "", fmt.Errorf("render %s: theme %s: %w", p.Slug, r.theme.Source, err)
	}
	out := b.String()
	if pageHref != "" {
		out = rewriteFragments(out, pageHref)
	}
	return out, nil
}

func (r *Renderer) slots() map[string]template.HTML {
	out := map[string]template.HTML{}
	for _, name := range r.theme.SlotNames() {
		out[name] = r.theme.Slot(name)
	}
	return out
}

// splitWordmark splits a trailing "." off the brand name so it can be painted in
// the accent colour.
func splitWordmark(name string) (string, string) {
	if strings.HasSuffix(name, ".") {
		return strings.TrimSuffix(name, "."), "."
	}
	return name, ""
}

// quickLinksJSON builds a small list of section landing pages for the search
// modal's empty state, derived from the bundle rather than hardcoded.
func (r *Renderer) quickLinksJSON() string {
	if r.quickLinksReady {
		return r.quickLinksCache
	}
	type link struct {
		Label string `json:"label"`
		Href  string `json:"href"`
	}
	var links []link
	add := func(label, href string) {
		if label == "" || href == "" {
			return
		}
		links = append(links, link{Label: label, Href: href})
	}
	base := r.urlBase()
	for _, s := range r.sections {
		if len(s.Pages) == 0 {
			continue
		}
		rootHref := ""
		for _, p := range s.Pages {
			if (s.ID == "" && p.Slug == "index") || (s.ID != "" && p.Slug == s.ID+"/index") {
				rootHref = base + encodeURIPath(p.Slug) + ".html"
				break
			}
		}
		if rootHref == "" {
			rootHref = base + encodeURIPath(s.Pages[0].Slug) + ".html"
		}
		add(s.Title, rootHref)
		if len(links) >= 6 {
			break
		}
	}
	b, _ := json.Marshal(links)
	r.quickLinksCache = string(b)
	r.quickLinksReady = true
	return r.quickLinksCache
}

func buildTOC(p Page) string {
	list := buildTOCList(p)
	if list == "" {
		return ""
	}
	return `<details class="toc" aria-label="On this page"><summary>On this page</summary>` + list + `</details>`
}

// buildTOCList renders the heading entries as a bare list, shared by the
// sidebar column and the dropdown panel. Both link to the same anchors, so
// rendering it twice introduces no duplicate ids. A single entry only repeats
// the page's one heading, so it takes two to render a list.
func buildTOCList(p Page) string {
	if len(p.TOC) < 2 {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<ul class="toc-list">`)
	for _, e := range p.TOC {
		fmt.Fprintf(&b, `<li><a href="#%s">%s</a></li>`, e.ID, template.HTMLEscapeString(e.Text))
	}
	b.WriteString(`</ul>`)
	return b.String()
}

// PageLink is one neighbor in the previous/next cards: a title and the URL
// it points at.
type PageLink struct {
	Title string
	URL   string
}

// pageNeighbors finds the pages around slug in its section, in sidebar order.
// Either side is nil at the ends, and both are nil when the page stands
// alone or is not found.
func (r *Renderer) pageNeighbors(section, slug string) (prev, next *PageLink) {
	if r.neighborCache == nil {
		r.neighborCache = map[string]*neighborCacheEntry{}
	}
	cacheKey := section + "\x00" + slug
	if entry, ok := r.neighborCache[cacheKey]; ok {
		return entry.prev, entry.next
	}
	link := func(p Page) *PageLink {
		title := p.Title
		if title == "" {
			title = p.Slug
		}
		return &PageLink{Title: title, URL: r.urlBase() + encodeURIPath(p.Slug) + ".html"}
	}
	for _, s := range r.sections {
		if s.ID != section {
			continue
		}
		for i, p := range s.Pages {
			if p.Slug != slug {
				continue
			}
			if i > 0 {
				prev = link(s.Pages[i-1])
			}
			if i+1 < len(s.Pages) {
				next = link(s.Pages[i+1])
			}
			r.neighborCache[cacheKey] = &neighborCacheEntry{prev: prev, next: next}
			return prev, next
		}
	}
	r.neighborCache[cacheKey] = &neighborCacheEntry{prev: nil, next: nil}
	return nil, nil
}

// prevNextHTML renders the previous/next cards for a page. Empty when the
// page has no neighbor on either side. A dated log entry walks the change log
// by date instead of its section.
func (r *Renderer) prevNextHTML(p Page) string {
	if older, newer, ok := r.logNeighbors(p); ok {
		return r.logPrevNextHTML(older, newer)
	}
	prev, next := r.pageNeighbors(p.Section, p.Slug)
	if prev == nil && next == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<nav class="prevnext" aria-label="More in this section">`)
	if prev != nil {
		fmt.Fprintf(&b, `<a class="prevnext-card prevnext-prev" href="%s"><span class="prevnext-dir">Previous</span><span class="prevnext-title">%s</span></a>`,
			prev.URL, template.HTMLEscapeString(prev.Title))
	}
	if next != nil {
		fmt.Fprintf(&b, `<a class="prevnext-card prevnext-next" href="%s"><span class="prevnext-dir">Next</span><span class="prevnext-title">%s</span></a>`,
			next.URL, template.HTMLEscapeString(next.Title))
	}
	b.WriteString(`</nav>`)
	return b.String()
}

// buildMeta renders the row under the title: the type chip, a log entry's
// date, tag chips, lifecycle and trust chips, a superseded link and the page's
// own download link. The type stays a span, since it names the page rather than
// pointing anywhere. Each tag links to its tag page, which lists every page
// carrying it. A tag with no URL form stays a span, so it never points at a
// page that was never written. A page with neither chips nor a source still
// renders no row.
func (r *Renderer) buildMeta(p Page, markdown string) string {
	var chips []string
	if p.Type != "" {
		chips = append(chips, fmt.Sprintf(`<span class="chip chip-type">%s</span>`, template.HTMLEscapeString(p.Type)))
	}
	if isLogEntry(p) {
		if d, ok := logDate(p); ok {
			chips = append(chips, logTimeHTML("page-date", d, r.cfg.lang(), false))
		}
	}
	for _, t := range p.Tags {
		name := strings.TrimSpace(t)
		if name == "" {
			continue
		}
		slug := slugify(name)
		if slug == "" {
			chips = append(chips, fmt.Sprintf(`<span class="tag-link">#%s</span>`, template.HTMLEscapeString(name)))
			continue
		}
		chips = append(chips, tagLink(r.urlBase(), slug, name))
	}
	if p.Status != "" && p.Status != "stable" {
		label := p.Status
		switch p.Status {
		case "deprecated":
			label = "Deprecated"
		case "draft":
			label = "Draft"
		}
		chips = append(chips, fmt.Sprintf(`<span class="chip">%s</span>`, template.HTMLEscapeString(label)))
	}
	switch staleStatus(p.StaleAfter, time.Now().UTC()) {
	case staleExpired:
		chips = append(chips, `<span class="chip">Stale</span>`)
	case staleMalformed:
		chips = append(chips, fmt.Sprintf(`<span class="chip" title="stale_after: %s">Malformed stale_after</span>`,
			template.HTMLEscapeString(p.StaleAfter)))
	}
	if p.TrustTier == trustHuman {
		chips = append(chips, `<span class="chip">Human-reviewed</span>`)
	} else if p.TrustTier == trustMachine {
		chips = append(chips, `<span class="chip">Machine-confirmed</span>`)
	}
	if p.SupersededBy != "" {
		if slug, ok := r.resolveConceptSlug(p.Slug, p.SupersededBy); ok {
			title := slug
			if target, found := r.findPageBySlug(slug); found {
				title = pageTitle(target)
			}
			href := r.urlBase() + strings.TrimSuffix(encodeURIPath(slug), ".md") + ".html"
			chips = append(chips, fmt.Sprintf(`<a class="chip" href="%s">Superseded by %s</a>`,
				template.HTMLEscapeString(href), template.HTMLEscapeString(title)))
		} else {
			chips = append(chips, fmt.Sprintf(`<span class="chip">Superseded by %s</span>`,
				template.HTMLEscapeString(p.SupersededBy)))
		}
	}
	if strings.EqualFold(strings.TrimSpace(p.Type), "Attested Computation") && !p.Contract.Attestable() {
		chips = append(chips, `<span class="chip">Not attestable</span>`)
	}
	if len(chips) == 0 && markdown == "" {
		return ""
	}
	row := `<div class="page-meta">` + strings.Join(chips, "")
	if markdown != "" {
		row += fmt.Sprintf(`<a class="page-download" href="%s" download>%s<span>Download Markdown</span></a>`,
			template.HTMLEscapeString(markdown), downloadArrow)
	}
	return row + `</div>`
}

// downloadArrow is the download glyph on the per-page Markdown link. It is
// decorative; the link's own text names the action.
const downloadArrow = `<svg class="page-download-icon" width="12" height="12" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M8 2v8m0 0 3-3m-3 3-3-3M3 13h10"/></svg>`

// ariaCurrentMark is the attribute a link to the page being read carries, so a
// screen reader announces the position the active class only paints. The value
// is the one the tag page writes on its current chip, so both constructs say
// position the same way.
const ariaCurrentMark = ` aria-current="true"`

func (r *Renderer) sidebarHTML(activeSection, activeSlug string) string {
	// A renderer with no sections, which is what a multi-site group index uses,
	// has no sidebar to show. Empty rather than an empty nav, so the template
	// can drop the column instead of reserving a blank rail.
	hasPages := false
	for _, sec := range r.sections {
		if len(sec.Pages) > 0 {
			hasPages = true
			break
		}
	}
	if !hasPages {
		return ""
	}
	var b strings.Builder
	base := r.urlBase()
	b.WriteString(`<nav class="side" aria-label="Documentation navigation">`)
	for _, sec := range r.sections {
		if len(sec.Pages) == 0 {
			continue
		}

		var rootPage *Page
		var childPages []Page
		for i := range sec.Pages {
			p := &sec.Pages[i]
			if (sec.ID == "" && (p.Slug == "index" || p.Slug == "")) || (sec.ID != "" && p.Slug == sec.ID+"/index") {
				rootPage = p
			} else {
				childPages = append(childPages, *p)
			}
		}

		secHref := ""
		secActive := ""
		secCurrent := ""
		if rootPage != nil {
			secHref = base + encodeURIPath(rootPage.Slug) + ".html"
			if rootPage.Slug == activeSlug {
				secActive = " active"
				secCurrent = ariaCurrentMark
			}
		}

		if len(childPages) == 0 {
			b.WriteString(`<div class="side-sec side-leaf"><div class="side-summary">`)
			if secHref != "" {
				fmt.Fprintf(&b, `<a href="%s" class="side-title-link%s"%s>%s</a>`, secHref, secActive, secCurrent, template.HTMLEscapeString(sec.Title))
			} else {
				fmt.Fprintf(&b, `<span class="side-title-text">%s</span>`, template.HTMLEscapeString(sec.Title))
			}
			b.WriteString(`</div></div>`)
			continue
		}

		isOpen := ""
		if sec.ID != "" && sec.ID == activeSection {
			isOpen = " open"
		} else if sec.ID == "" && activeSection == "" && activeSlug != "index" && activeSlug != "" {
			isOpen = " open"
		}

		b.WriteString(`<details class="side-sec" name="wiki-sections"` + isOpen + `>`)
		b.WriteString(`<summary class="side-summary">`)
		if secHref != "" {
			fmt.Fprintf(&b, `<a href="%s" class="side-title-link%s"%s>%s</a>`, secHref, secActive, secCurrent, template.HTMLEscapeString(sec.Title))
		} else {
			fmt.Fprintf(&b, `<span class="side-title-text">%s</span>`, template.HTMLEscapeString(sec.Title))
		}
		b.WriteString(`<span class="side-chevron" aria-hidden="true"><svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><path d="M6 9l6 6 6-6"/></svg></span>`)
		b.WriteString(`</summary>`)
		b.WriteString(`<ul>`)
		r.writeSidebarEntries(&b, base, sec, childPages, activeSlug)
		b.WriteString(`</ul></details>`)
	}
	b.WriteString(`</nav>`)
	return b.String()
}

// sidebarGroup is the pages of a section that share a directory. dir is that
// directory's name, path its slug prefix, root its index.md if it has one,
// pages the pages directly in it, and groups the directories below it.
type sidebarGroup struct {
	dir    string
	path   string
	root   *Page
	pages  []Page
	groups []sidebarGroup
}

// childBase is the path the first segment of a slug is measured against: the
// section's own path for a named section, and nothing for the bundle root,
// whose pages carry no section prefix.
func childBase(secID string) string {
	if secID == "" {
		return ""
	}
	return secID + "/"
}

// groupChildren splits a set of pages by the first path segment below prefix,
// so a page at mods/acp-agents/architecture belongs to the acp-agents group. A
// page directly in prefix is returned as a loose page. The group's own index.md
// is pulled out as the group root rather than left among its pages, and the
// group's remaining pages are split again by the next segment.
func groupChildren(prefix string, pages []Page) (loose []Page, groups []sidebarGroup) {
	base := childBase(prefix)
	byDir := map[string]*sidebarGroup{}
	var order []string
	for _, p := range pages {
		rest := strings.TrimPrefix(p.Slug, base)
		dir, tail, hasDir := strings.Cut(rest, "/")
		if !hasDir {
			loose = append(loose, p)
			continue
		}
		g, ok := byDir[dir]
		if !ok {
			g = &sidebarGroup{dir: dir}
			byDir[dir] = g
			order = append(order, dir)
		}
		if tail == "index" {
			p := p
			g.root = &p
			continue
		}
		g.pages = append(g.pages, p)
	}
	// Directory order, not the order a page happened to sort first: a group must
	// not move when an entry's title changes.
	sort.Strings(order)
	for _, dir := range order {
		g := byDir[dir]
		g.path = dir
		if prefix != "" {
			g.path = prefix + "/" + dir
		}
		g.pages, g.groups = groupChildren(g.path, g.pages)
		groups = append(groups, *g)
	}
	return loose, groups
}

// writeSidebarEntries writes the items of one section: its loose pages first,
// then a nested disclosure per sub-directory group. A group with no pages or
// groups of its own beyond its index is a leaf, like a section with only a home
// page.
func (r *Renderer) writeSidebarEntries(b *strings.Builder, base string, sec Section, pages []Page, activeSlug string) {
	loose, groups := groupChildren(sec.ID, pages)
	for _, page := range loose {
		r.writeSidebarItem(b, base, page, activeSlug, "")
	}
	for _, g := range groups {
		r.writeSidebarGroup(b, base, g, activeSlug, sec.ID)
	}
}

// writeSidebarItem writes one page as a list item. prefix is the title of the
// group the page sits in, empty for a loose page, and lets a page drop a name
// the group heading already carries.
func (r *Renderer) writeSidebarItem(b *strings.Builder, base string, page Page, activeSlug, prefix string) {
	active := ""
	cur := ""
	if page.Slug == activeSlug {
		active = ` class="active"`
		cur = ariaCurrentMark
	}
	title := page.Nav
	if title == "" {
		title = page.Title
	}
	if title == "" {
		title = page.Slug
	}
	title = sidebarLabel(title, prefix)
	fmt.Fprintf(b, `<li%s><a href="%s%s.html"%s>%s</a></li>`, active, base, encodeURIPath(page.Slug), cur, template.HTMLEscapeString(title))
}

// writeSidebarGroup writes a sub-directory of a section as its own list item: a
// nested disclosure when it holds pages or groups, and a plain link when it
// holds only its index. The disclosure's summary is the group's index page when
// it has one, so the heading is a link the way a section heading is. parent
// names the level the disclosure belongs to, so a section opens one of its own
// groups at a time and each nested level does the same.
func (r *Renderer) writeSidebarGroup(b *strings.Builder, base string, g sidebarGroup, activeSlug, parent string) {
	// label is what the heading shows, honouring a page's nav override; prefix
	// is the group's own title, so a child that repeats it is shortened in the
	// rail whichever label the heading ends up carrying.
	label := titleCase(g.dir)
	prefix := label
	href := ""
	if g.root != nil {
		href = base + encodeURIPath(g.root.Slug) + ".html"
		if g.root.Title != "" {
			label = g.root.Title
			prefix = g.root.Title
		}
		if g.root.Nav != "" {
			label = g.root.Nav
		}
	}

	if len(g.pages) == 0 && len(g.groups) == 0 && g.root != nil {
		active := ""
		cur := ""
		if g.root.Slug == activeSlug {
			active = ` class="active"`
			cur = ariaCurrentMark
		}
		fmt.Fprintf(b, `<li class="side-leaf"><a%s%s href="%s">%s</a></li>`, active, cur, href, template.HTMLEscapeString(label))
		return
	}

	open := ""
	if groupHolds(g, activeSlug) {
		open = " open"
	}
	cur := ""
	if g.root != nil && g.root.Slug == activeSlug {
		cur = ariaCurrentMark
	}

	fmt.Fprintf(b, `<li><details class="side-sub" name="wiki-sub-%s"%s><summary class="side-subsum">`, template.HTMLEscapeString(parent), open)
	if href != "" {
		fmt.Fprintf(b, `<a href="%s"%s>%s</a>`, href, cur, template.HTMLEscapeString(label))
	} else {
		fmt.Fprintf(b, `<span>%s</span>`, template.HTMLEscapeString(label))
	}
	b.WriteString(`<span class="side-chevron" aria-hidden="true"><svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><path d="M6 9l6 6 6-6"/></svg></span>`)
	b.WriteString(`</summary><ul>`)
	for _, page := range g.pages {
		r.writeSidebarItem(b, base, page, activeSlug, prefix)
	}
	for _, sub := range g.groups {
		r.writeSidebarGroup(b, base, sub, activeSlug, g.path)
	}
	b.WriteString(`</ul></details></li>`)
}

// groupHolds reports whether slug is the group's root, one of its pages, or a
// page of a group below it. The disclosure for the current page stays open at
// every level above it.
func groupHolds(g sidebarGroup, slug string) bool {
	if g.root != nil && g.root.Slug == slug {
		return true
	}
	for _, p := range g.pages {
		if p.Slug == slug {
			return true
		}
	}
	for _, sub := range g.groups {
		if groupHolds(sub, slug) {
			return true
		}
	}
	return false
}

// sidebarLabel shortens a page label for the rail by dropping a group prefix the
// group heading already shows, so a folder's pages read as its leaves rather
// than repeating the folder name on every row. The prefix must end on a word
// boundary: without that guard "AX" would turn "AXIOM" into "IOM".
func sidebarLabel(title, prefix string) string {
	title = strings.TrimSpace(title)
	prefix = strings.TrimSpace(prefix)
	if prefix == "" {
		return title
	}
	t, p := []rune(title), []rune(prefix)
	if len(t) <= len(p) || !strings.EqualFold(string(t[:len(p)]), prefix) {
		return title
	}
	rest := t[len(p):]
	switch rest[0] {
	case ' ', '\t', ':', '-', '\u2013', '\u2014', '·', ',':
	default:
		return title
	}
	rest = []rune(strings.TrimLeft(string(rest), " \t:,-\u2013\u2014·"))
	if len(rest) == 0 {
		return title
	}
	return upperFirst(string(rest))
}

// upperFirst upper-cases the first rune of a label. It is by rune rather than by
// byte, so a multi-byte first character is not sliced into a replacement
// character.
func upperFirst(s string) string {
	if s == "" {
		return s
	}
	r, size := utf8.DecodeRuneInString(s)
	return strings.ToUpper(string(r)) + s[size:]
}

// navExtArrow marks a link that leaves the wiki. It is decorative: the
// new-tab behaviour is carried by the link's own label for a screen reader.
const navExtArrow = `<svg class="nav-ext" width="10" height="10" viewBox="0 0 12 12" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4.2 7.8 7.8 4.2M5 4.2h3.2V7.4"/></svg>`

// external reports whether a target leaves the wiki. Only http and https count:
// a relative target is a page of this site, and a mailto or tel is handed to
// the system rather than opened in a window.
func external(target string) bool {
	t := strings.ToLower(strings.TrimSpace(target))
	return strings.HasPrefix(t, "http://") || strings.HasPrefix(t, "https://")
}

// topNavLink renders one header link. An http or https target leaves the wiki:
// it opens in a new tab and says so, with the arrow as the visible signal and
// the same words in the label for a screen reader. Any other target is a page of
// this bundle and resolves as a body link does, from the bundle root, so
// "usage/cli.md" becomes the rendered page under the base and opens in the same
// tab. Label and href are escaped, since both come from configuration rather
// than the bundle.
func (r *Renderer) topNavLink(l NavLink) string {
	label := template.HTMLEscapeString(l.Label)
	href := r.linkPath("", l.URL)
	attrs := ""
	if external(l.URL) {
		href = l.URL
		attrs = fmt.Sprintf(` target="_blank" rel="noopener noreferrer" aria-label="%s"`,
			template.HTMLEscapeString(l.Label+" (opens in a new tab)"))
		label += navExtArrow
	}
	return fmt.Sprintf(`<a href="%s"%s>%s</a>`, template.HTMLEscapeString(href), attrs, label)
}

// topNavHTML renders the header's links in the order they were configured,
// whether in-wiki or outbound. The header has no headings to group them under,
// and the arrow already marks the ones that leave, so the order stands.
func (r *Renderer) topNavHTML() string {
	var b strings.Builder
	for _, l := range parseNav(r.cfg.Brand.NavLinks) {
		b.WriteString(r.topNavLink(l))
	}
	return b.String()
}

// topNavMatching renders the configured links whose kind matches wantExternal.
// The drawer needs the two kinds apart: an in-wiki link is a page of this site,
// not somewhere else, so it does not belong under the heading the outbound links
// get. Empty when none of that kind are configured.
func (r *Renderer) topNavMatching(wantExternal bool) string {
	var b strings.Builder
	for _, l := range parseNav(r.cfg.Brand.NavLinks) {
		if external(l.URL) == wantExternal {
			b.WriteString(r.topNavLink(l))
		}
	}
	return b.String()
}

func (r *Renderer) breadcrumbHTML(p Page) string {
	base := r.urlBase()
	// Tag pages belong to no section. A single bundle reads Docs / Tags / #tag,
	// with Tags as unclassed text since there is no tag index page to point it
	// at and no theme class for a non-current, non-link crumb. The slug prefix
	// alone is not enough: a tags/ section holds real pages, so the empty
	// section marks the synthetic ones. The title already carries the hash. A
	// tree keeps the trail of the wiki the tag page belongs to and then appends
	// Tags / #tag: the page is a page of that wiki, so dropping the trail would
	// give it a different navigational model from the page the reader came
	// from.
	if p.Section == "" && strings.HasPrefix(p.Slug, "tags/") {
		sep := `<span class="crumb-sep">/</span>`
		var parts []string
		if r.treeBase != "" {
			// A tag page is never its wiki's home, so the node crumbs are
			// links: the wiki title points at the wiki home and Tags follows it.
			parts = r.treeTrailParts(false)
		} else {
			parts = append(parts, `<a href="`+r.siteHomeURL("")+`">Docs</a>`)
		}
		parts = append(parts, `<span>Tags</span>`)
		title := p.Title
		if title == "" {
			title = p.Slug
		}
		// The title carries the hash; split it off so themes can mute it
		// the way tag chips do.
		name := strings.TrimPrefix(title, "#")
		parts = append(parts, fmt.Sprintf(`<span class="crumb-cur"><span class="tag-hash">#</span>%s</span>`,
			template.HTMLEscapeString(name)))
		return strings.Join(parts, sep)
	}
	if r.treeBase != "" {
		return r.treeBreadcrumbHTML(p)
	}
	parts := []string{`<a href="` + r.siteHomeURL("") + `">Docs</a>`}
	if p.Section != "" {
		for _, s := range r.sections {
			if s.ID != p.Section {
				continue
			}
			if sectionHasIndex(s) {
				parts = append(parts, crumbLink(base+s.ID+"/index.html", s.Title))
			} else {
				parts = append(parts, crumbText(s.Title))
			}
			break
		}
	}
	title := p.Title
	if title == "" {
		title = p.Slug
	}
	parts = append(parts, crumbCur(title))
	return strings.Join(parts, `<span class="crumb-sep">/</span>`)
}

// sectionHasIndex reports whether a section has an index page to link a crumb
// at. A section without one has no page at its index path, so its crumb is text
// rather than a dead link.
func sectionHasIndex(s Section) bool {
	for _, p := range s.Pages {
		if p.Slug == s.ID+"/index" {
			return true
		}
	}
	return false
}

// treeBreadcrumbHTML builds the trail of a page in a multi-site tree: the tree
// title at the root, then a crumb per folder down to the page's own wiki or
// group, then the same section and page crumbs a single bundle gets. The tree
// title replaces the hardcoded "Docs" of a single bundle, and a folder links to
// the group index that lists what is below it. The current node's own crumb is
// a link on a deeper page and the current crumb on its home, so a wiki home is
// one click away and never linked to itself.
func (r *Renderer) treeBreadcrumbHTML(p Page) string {
	base := r.urlBase()
	sep := `<span class="crumb-sep">/</span>`
	home := r.nodeIsHome(p)
	parts := r.treeTrailParts(home)
	if home {
		return strings.Join(parts, sep)
	}
	if p.Section != "" {
		for _, s := range r.sections {
			if s.ID == p.Section {
				if sectionHasIndex(s) {
					parts = append(parts, crumbLink(base+s.ID+"/index.html", s.Title))
				} else {
					parts = append(parts, crumbText(s.Title))
				}
				break
			}
		}
	}
	title := p.Title
	if title == "" {
		title = p.Slug
	}
	parts = append(parts, crumbCur(title))
	return strings.Join(parts, sep)
}

// treeTrailParts builds the crumbs from the tree root down to the page's own
// wiki or group. The tree title links to the tree base, each folder to the group
// index that lists what is below it, and the node's title to its own home.
// nodeCurrent marks the node's own crumb as the current page instead of a link
// to it, which is how a node's home page ends the trail at itself. The tree root
// has no crumb above it, so its title is returned alone, as the current crumb
// when the page is the root's home and a link to the tree base otherwise.
func (r *Renderer) treeTrailParts(nodeCurrent bool) []string {
	if r.siteRel == "" {
		if nodeCurrent {
			return []string{crumbCur(r.cfg.Brand.Title)}
		}
		return []string{crumbLink(r.siteHomeURL(""), r.cfg.Brand.Title)}
	}
	parts := []string{crumbLink(r.siteHomeURL(""), r.cfg.Brand.Title)}
	for _, c := range r.siteTrail {
		parts = append(parts, crumbLink(c.Href, c.Title))
	}
	nodeTitle := r.siteTitle
	if nodeTitle == "" {
		nodeTitle = r.cfg.Brand.Title
	}
	if nodeCurrent {
		return append(parts, crumbCur(nodeTitle))
	}
	return append(parts, crumbLink(r.siteHomeURL(r.siteRel), nodeTitle))
}

// nodeIsHome reports whether a page is its node's own home: the wiki's
// index.md, or any page of a synthetic group index. It is what keeps the node's
// own crumb from being both a link and the current crumb.
func (r *Renderer) nodeIsHome(p Page) bool {
	if r.groupIndex {
		return true
	}
	return p.Section == "" && p.Slug == "index"
}

func crumbLink(href, title string) string {
	return fmt.Sprintf(`<a href="%s">%s</a>`, template.HTMLEscapeString(href), template.HTMLEscapeString(title))
}

// crumbText renders a breadcrumb segment that has no page to link at, such as a
// section without an index.
func crumbText(title string) string {
	return fmt.Sprintf(`<span>%s</span>`, template.HTMLEscapeString(title))
}

// crumbCur renders the current breadcrumb segment. It carries the crumb-cur
// class the stylesheet and the DOM contract expect.
func crumbCur(title string) string {
	return fmt.Sprintf(`<span class="crumb-cur">%s</span>`, template.HTMLEscapeString(title))
}

func stripLeadingH1(body, title string) string {
	trimmed := strings.TrimSpace(body)
	if strings.HasPrefix(trimmed, "<h1") {
		idx := strings.Index(trimmed, "</h1>")
		if idx != -1 {
			return strings.TrimSpace(trimmed[idx+5:])
		}
	}
	return body
}

// titleLongMin is the title length, in runes, past which a page sets
// TitleLong. At the full display size a longer title wraps to three lines on a
// desktop.
const titleLongMin = 40

// metaDescriptionMax is where a meta description drawn from the body is cut,
// in runes. Search engines truncate a snippet at about this length.
const metaDescriptionMax = 160

// pageLead returns the lead paragraph for a page: its description, unless that
// is empty or only repeats the title once case and outer space are ignored.
func pageLead(description, title string) string {
	d := strings.TrimSpace(description)
	if d == "" || strings.EqualFold(d, strings.TrimSpace(title)) {
		return ""
	}
	return d
}

// firstParagraphText returns the text of the first <p> in rendered HTML, with
// tags dropped, entities decoded and whitespace collapsed, cut to max runes at
// a word boundary. It is empty when the body has no paragraph with text.
func firstParagraphText(body string, max int) string {
	rest := body
	for {
		start := strings.Index(rest, "<p>")
		if start < 0 {
			return ""
		}
		rest = rest[start+len("<p>"):]
		end := strings.Index(rest, "</p>")
		if end < 0 {
			return ""
		}
		text := strings.Join(strings.Fields(html.UnescapeString(stripTags(rest[:end]))), " ")
		rest = rest[end:]
		if text == "" {
			continue
		}
		return cutAtWord(text, max)
	}
}

// stripTags drops every <...> run from s. The input is renderer output, where
// a literal < in text is always escaped, so a bare < always opens a tag.
func stripTags(s string) string {
	var b strings.Builder
	in := false
	for _, r := range s {
		switch {
		case r == '<':
			in = true
		case r == '>' && in:
			in = false
		case !in:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// cutAtWord shortens s to at most max runes, ending on a word boundary when the
// prefix has one, and marks the cut with an ellipsis inside the limit.
func cutAtWord(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	cut := string(runes[:max-1])
	if i := strings.LastIndexByte(cut, ' '); i > 0 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " ,;:.") + "…"
}
