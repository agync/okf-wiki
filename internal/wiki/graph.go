package wiki

import (
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

// graphVersion is the schema version of graph.json. A reader checks it before
// relying on a field, so a later shape can ship beside this one instead of
// being guessed at.
const graphVersion = 1

// pageLink is one Markdown link found while parsing a page. To is the target's
// page slug inside this wiki; Cross is the tree-relative page path when the
// link climbs to a sibling wiki. Anchor is the heading the link sits under and
// Text what the reader sees. An in-wiki target is resolved into a graph edge
// after every page is known, so a target the bundle does not contain can become
// a stub instead of a dead edge. A cross-wiki target is resolved by the tree
// after every wiki has rendered.
type pageLink struct {
	To           string
	TargetAnchor string
	Cross        string // tree-relative page path when the link leaves this wiki
	BrokenCross  string // tree-relative path whose wiki was not rendered
	Anchor       string
	Heading      string
	Text         string
}

// pageTitle is the page's display title, falling back to its slug when neither
// frontmatter nor the body supplied one.
func pageTitle(p Page) string {
	if p.Title != "" {
		return p.Title
	}
	return p.Slug
}

// labelMax is how much of a title a one-line name gets. The graph draws it on a
// canvas label, a list row, a details heading, and a neighbour button, and
// beyond this it stops naming a node and starts reading as a paragraph.
const labelMax = 64

// graphLabel is the optional short form of a node title. It is empty when the
// title already fits, so a catalogue carries a label only where it says
// something the title does not.
func graphLabel(title string) string {
	if label := displayLabel(title); label != title {
		return label
	}
	return ""
}

// displayLabel shortens a title into a name. A long title is usually a
// summary: it opens with a list marker, a document path, or a sentence longer
// than the line, and the reader needs the first clause rather than the whole
// paragraph. The full title stays in the catalogue for search, the details
// panel, and the page itself.
func displayLabel(title string) string {
	s := strings.Join(strings.Fields(title), " ")
	if s == "" {
		return ""
	}
	// A title written as a Markdown list item keeps its bullet, which names
	// nothing once the marker is the first thing on the line.
	for _, marker := range []string{"- ", "* ", "+ "} {
		if strings.HasPrefix(s, marker) {
			s = strings.TrimSpace(strings.TrimPrefix(s, marker))
			break
		}
	}
	// An entry written as "path/to/page.md: what happened" leads with a file
	// path. The sentence after it is the name a reader recognises, so the
	// path is dropped when it is one word rather than a sentence of its own.
	if i := strings.Index(s, ".md: "); i > 0 && !strings.ContainsAny(s[:i], " \t") {
		s = s[i+len(".md: "):]
	}
	runes := []rune(s)
	if len(runes) <= labelMax {
		return s
	}
	// A sentence that ends inside the limit is already a name; cutting it
	// further would only lose the end of a thought.
	for i := 0; i < labelMax; i++ {
		if sentenceEnd(runes, i) {
			return string(runes[:i+1])
		}
	}
	cut := labelMax - 1
	for cut > 0 && runes[cut-1] != ' ' {
		cut--
	}
	if cut == 0 {
		cut = labelMax - 1
	}
	return strings.TrimRight(string(runes[:cut]), " \t,;:.-") + "\u2026"
}

// sentenceEnd reports whether runes[i] closes a sentence a label can end on.
// A full stop is not enough on its own: "e.g.", "Dr." and "No." are full stops
// in the middle of a name, and a bracket left open means the sentence runs on.
func sentenceEnd(runes []rune, i int) bool {
	if runes[i] != '.' && runes[i] != '!' && runes[i] != '?' {
		return false
	}
	if i+2 >= len(runes) || runes[i+1] != ' ' || !unicode.IsUpper(runes[i+2]) {
		return false
	}
	start := i
	for start > 0 && !unicode.IsSpace(runes[start-1]) {
		start--
	}
	if abbreviation(runes[start:i]) {
		return false
	}
	depth := 0
	for _, r := range runes[:i+1] {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
		}
	}
	return depth == 0
}

// abbreviation reports whether the word before a full stop is a shortened word
// rather than the end of a sentence. A token that carries a dot ("i.e.") or a
// one-letter initial is one, and so is the short set that starts a name.
func abbreviation(word []rune) bool {
	if strings.Contains(string(word), ".") {
		return true
	}
	// A single letter is an initial ("J."); a single digit ends a sentence
	// ("Upgraded to 8.").
	if len(word) == 0 || (len(word) == 1 && !unicode.IsDigit(word[0])) {
		return true
	}
	switch string(word) {
	case "Dr", "Mr", "Mrs", "Ms", "No", "vs", "etc", "St", "Jr", "Sr", "cf", "al":
		return true
	}
	return false
}

// sectionHeading is a section's display title, with the fallback the
// navigation uses for the section that holds root-level pages.
func sectionHeading(s Section) string {
	if s.Title != "" {
		return s.Title
	}
	return "Overview"
}

// GraphNode is one page or tag. ID is "page:" plus the page slug, or "tag:"
// plus the tag slug, so the two kinds share one ID space without a file named
// "tag:foo.md" colliding with the hub for a tag called foo. A stub is a page
// that an in-bundle link names and the bundle does not contain: it has no URL
// and exists so the broken link is in the catalogue.
type GraphNode struct {
	ID string `json:"id"`
	// Title is the page title as written. Label is the short form the view
	// draws where a name has to fit on a line, and is left out when the title
	// already fits, so a reader that knows only Title still has a name.
	Title     string   `json:"title"`
	Label     string   `json:"label,omitempty"`
	URL       string   `json:"url,omitempty"`
	Kind      string   `json:"kind"` // "page" or "tag"
	Section   string   `json:"section,omitempty"`
	SectionID string   `json:"sectionId,omitempty"`
	Type      string   `json:"type,omitempty"`
	Status    string   `json:"status,omitempty"`
	Trust     string   `json:"trust,omitempty"`
	Stale     bool     `json:"stale,omitempty"`
	Drifted   bool     `json:"drifted,omitempty"`
	Tags      []string `json:"tags,omitempty"`
	Stub      bool     `json:"stub,omitempty"`
	// Site and SiteKey are set only in a tree's aggregate, where they name the
	// wiki a node came from and its path under the tree root.
	Site    string `json:"site,omitempty"`
	SiteKey string `json:"siteKey,omitempty"`
}

// GraphEdge is one relation. Kind is "link" for a Markdown link, "tag" for a
// frontmatter tag, "path" for a frontmatter path field that resolves to a
// concept, or "previous"/"next" for the page order inside a section. A link
// carries the heading anchor and the link text that place it in the page; a
// path edge names its frontmatter field; the page-order edges carry neither.
type GraphEdge struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Kind   string `json:"kind"`
	Field  string `json:"field,omitempty"`
	Anchor string `json:"anchor,omitempty"`
	Text   string `json:"text,omitempty"`
}

// GraphIndex is graph.json: the structural graph of a bundle, or of a tree with
// each wiki's IDs namespaced.
type GraphIndex struct {
	Version  int         `json:"version"`
	RenderID string      `json:"renderId,omitempty"`
	Nodes    []GraphNode `json:"nodes"`
	Edges    []GraphEdge `json:"edges"`
}

// pageNodeID is the catalogue ID of a page. Pages and tags share one ID space,
// so both carry a kind prefix: a page file may legally be named "tag:foo.md",
// and a raw slug would then collide with the hub for a tag called foo.
func pageNodeID(slug string) string { return "page:" + slug }

// BuildGraph collects one node per page and per tag, a link edge for every
// in-bundle Markdown link, a tag edge for every frontmatter tag, and a path
// edge for every frontmatter path field that resolves to a concept. An
// in-bundle link whose target the bundle does not contain becomes a stub node,
// so a broken link is visible rather than silently missing. Order follows the
// render's page order, which keeps the file byte-stable for an unchanged
// bundle.
func (r *Renderer) BuildGraph() GraphIndex {
	var driftedSet map[string]bool
	if r.cfg.Repo != "" {
		driftedSet = map[string]bool{}
		if drift := newDriftResolver(r.cfg.Content, r.cfg.Repo); drift != nil {
			for _, s := range r.sections {
				for _, p := range s.Pages {
					for _, f := range drift.checkPage(p) {
						if f.Rule == "okf/drift/code-changed" || f.Rule == "okf/drift/source-missing" {
							driftedSet[p.Slug] = true
						}
					}
				}
			}
		}
	}
	return r.buildGraphWithDrifted(driftedSet)
}

func driftedSlugsFromReport(rep CheckReport) map[string]bool {
	out := map[string]bool{}
	for _, f := range rep.Findings {
		if f.Rule == "okf/drift/code-changed" || f.Rule == "okf/drift/source-missing" {
			slug := strings.TrimPrefix(f.Page, "page:")
			out[slug] = true
		}
	}
	return out
}

func (r *Renderer) buildGraphWithDrifted(driftedSet map[string]bool) GraphIndex {
	g := GraphIndex{Version: graphVersion, Nodes: []GraphNode{}, Edges: []GraphEdge{}}
	byID := make(map[string]int)
	pageSet := map[string]bool{}
	now, err := time.Parse("2006-01-02", r.generatedAt)
	if err != nil {
		now = time.Now().UTC()
	}

	for _, s := range r.sections {
		for _, p := range s.Pages {
			id := pageNodeID(p.Slug)
			byID[id] = len(g.Nodes)
			pageSet[p.Slug] = true
			title := pageTitle(p)
			g.Nodes = append(g.Nodes, GraphNode{
				ID:        id,
				Title:     title,
				Label:     graphLabel(title),
				URL:       r.urlBase() + encodeURIPath(p.Slug) + ".html",
				Kind:      "page",
				Section:   sectionHeading(s),
				SectionID: s.ID,
				Type:      p.Type,
				Status:    p.Status,
				Trust:     p.TrustTier,
				Stale:     staleStatus(p.StaleAfter, now) != staleFresh,
				Drifted:   driftedSet[p.Slug],
				Tags:      p.Tags,
			})
		}
	}

	for _, s := range r.sections {
		for _, p := range s.Pages {
			from := pageNodeID(p.Slug)
			seen := make(map[string]bool)
			for _, l := range p.links {
				if l.Cross != "" || l.BrokenCross != "" || l.To == "" {
					continue
				}
				key := "link\x00" + l.To + "\x00" + l.Anchor
				if seen[key] {
					continue
				}
				seen[key] = true
				to, ok := byID[pageNodeID(l.To)]
				if !ok {
					to = addStubNode(&g, byID, l.To)
				}
				g.Edges = append(g.Edges, GraphEdge{
					From:   from,
					To:     g.Nodes[to].ID,
					Kind:   "link",
					Anchor: l.Anchor,
					Text:   l.Text,
				})
			}
			for _, ref := range pagePathFields(p) {
				slug, ok := r.resolveConceptSlug(p.Slug, ref.Value)
				if !ok || slug == p.Slug || !pageSet[slug] {
					continue
				}
				key := "path\x00" + slug + "\x00" + ref.Field
				if seen[key] {
					continue
				}
				seen[key] = true
				g.Edges = append(g.Edges, GraphEdge{
					From:  from,
					To:    pageNodeID(slug),
					Kind:  "path",
					Field: ref.Field,
				})
			}
			for _, tag := range p.Tags {
				name := strings.TrimSpace(tag)
				slug := slugify(name)
				if slug == "" {
					continue
				}
				id := "tag:" + slug
				if _, ok := byID[id]; !ok {
					byID[id] = len(g.Nodes)
					title := "#" + name
					g.Nodes = append(g.Nodes, GraphNode{
						ID:    id,
						Title: title,
						Label: graphLabel(title),
						URL:   r.urlBase() + "tags/" + slug + ".html",
						Kind:  "tag",
					})
				}
				key := "tag\x00" + id
				if seen[key] {
					continue
				}
				seen[key] = true
				g.Edges = append(g.Edges, GraphEdge{From: from, To: id, Kind: "tag"})
			}
		}
	}

	// Page order is structural navigation, not a Markdown link. Keep it in the
	// catalogue so agents and exporters see previous/next without guessing from
	// section order; the browser can choose whether to draw those edges.
	for _, s := range r.sections {
		ids := make([]string, 0, len(s.Pages))
		for _, p := range s.Pages {
			ids = append(ids, pageNodeID(p.Slug))
		}
		for i := 1; i < len(ids); i++ {
			g.Edges = append(g.Edges,
				GraphEdge{From: ids[i-1], To: ids[i], Kind: "next"},
				GraphEdge{From: ids[i], To: ids[i-1], Kind: "previous"},
			)
		}
	}
	return g
}

// addStubNode records a page an in-bundle link names but the bundle does not
// contain. The title is the last path segment, so a reader sees a page name
// rather than the whole slug.
func addStubNode(g *GraphIndex, byID map[string]int, slug string) int {
	title := path.Base(slug)
	if title == "index" || title == "." {
		if dir := path.Base(path.Dir(slug)); dir != "." && dir != "/" {
			title = dir
		} else {
			title = slug
		}
	}
	id := pageNodeID(slug)
	byID[id] = len(g.Nodes)
	g.Nodes = append(g.Nodes, GraphNode{ID: id, Title: title, Label: graphLabel(title), Kind: "page", Stub: true})
	return len(g.Nodes) - 1
}

// GraphJSON returns the JSON representation of the structural graph.
func (r *Renderer) GraphJSON() ([]byte, error) {
	g := r.BuildGraph()
	g.RenderID = agentRenderID(r.AgentPages())
	return graphJSON(g)
}

// graphJSON marshals a catalogue with its empty arrays present, so a consumer
// always finds nodes and edges rather than null.
func graphJSON(g GraphIndex) ([]byte, error) {
	if g.Version == 0 {
		g.Version = graphVersion
	}
	if g.Nodes == nil {
		g.Nodes = []GraphNode{}
	}
	if g.Edges == nil {
		g.Edges = []GraphEdge{}
	}
	return json.Marshal(g)
}

// graphShell returns a copy of the renderer for the graph view: no sections, so
// the page has no sidebar and the drawing gets the full width. The tree fields
// stay, so a root wiki's view carries the tree base and names its tree.
func (r *Renderer) graphShell() *Renderer {
	shell := *r
	shell.sections = nil
	shell.graphPage = true
	return &shell
}

// RenderGraphPage wraps the graph view in the themed shell. inline carries the
// catalogue when the view is inlined; nil leaves the client to fetch graph.json.
// The client asset is part of the theme, so it carries the same version query as
// every other asset.
func (r *Renderer) RenderGraphPage(inline []byte) (string, error) {
	if len(inline) > 0 && !json.Valid(inline) {
		return "", fmt.Errorf("graph page: inline catalogue is not valid JSON")
	}
	return r.RenderPage(Page{
		Slug:        "graph",
		Title:       "Knowledge graph",
		Description: "Wikis, pages and tags as nodes, and the links and tags between them.",
		Body:        r.graphPageBody(inline),
		Synthetic:   true,
	})
}

// graphPageBody is the view's markup: a control row, the SVG the client fills,
// a details panel, and the optional inline catalogue. Every value that comes
// from configuration is HTML-escaped here; the catalogue is JSON, whose encoder
// escapes the angle brackets that could close the script element.
func (r *Renderer) graphPageBody(inline []byte) string {
	base := r.graphBase()
	var b strings.Builder
	b.WriteString(`<div class="graph-app" id="graphApp" data-graph-base="`)
	b.WriteString(template.HTMLEscapeString(base))
	b.WriteString(`">`)
	b.WriteString(`<div class="graph-toolbar" role="group" aria-label="Graph controls">`)
	b.WriteString(`<label class="graph-field graph-search"><span class="graph-field-label visually-hidden">Filter</span>`)
	b.WriteString(`<input type="search" id="graphFilter" placeholder="Filter by title, tag or section" autocomplete="off" spellcheck="false"></label>`)
	b.WriteString(`<button type="button" class="graph-filters-btn" id="graphFiltersBtn" aria-expanded="false" aria-controls="graphFilters">`)
	b.WriteString(`<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M4 6h16M7 12h10M10 18h4"/></svg>Filters</button>`)
	b.WriteString(`<div class="graph-filters" id="graphFilters">`)
	b.WriteString(`<label class="graph-field" id="graphSiteField" hidden><span class="graph-field-label visually-hidden">Wiki</span>`)
	b.WriteString(`<select id="graphSite"></select></label>`)
	b.WriteString(`<label class="graph-field" id="graphTypeField" hidden><span class="graph-field-label visually-hidden">Type</span>`)
	b.WriteString(`<select id="graphType"></select></label>`)
	b.WriteString(`<label class="graph-field" id="graphKindField"><span class="graph-field-label visually-hidden">Show</span>`)
	b.WriteString(`<select id="graphKind"><option value="all">All nodes</option><option value="page">Pages</option>`)
	b.WriteString(`<option value="tag">Tags</option><option value="stub">Missing pages</option></select></label>`)
	b.WriteString(`<details class="graph-tags" id="graphTags"><summary class="graph-tags-summary" id="graphTagsSummary">Tags: any</summary><div class="graph-tags-menu" id="graphTagsMenu" role="group" aria-label="Filter by tag"></div></details>`)
	b.WriteString(`<details class="graph-menu" id="graphDisplay"><summary class="graph-menu-summary">Display</summary><div class="graph-menu-panel" role="group" aria-label="Display">`)
	b.WriteString(`<label class="graph-check" id="graphSectionsField"><input type="checkbox" id="graphSections" checked> Sections</label>`)
	b.WriteString(`<label class="graph-check" id="graphTagHubsField"><input type="checkbox" id="graphTagHubs" checked> Tag hubs</label>`)
	b.WriteString(`<label class="graph-check" id="graphLabelsField"><input type="checkbox" id="graphLabels" checked> Labels</label>`)
	b.WriteString(`<label class="graph-check" id="graphTrustField"><input type="checkbox" id="graphTrust"> Color by trust</label>`)
	b.WriteString(`</div></details>`)
	b.WriteString(`<details class="graph-path" id="graphPath"><summary class="graph-path-summary">Path between pages</summary><div class="graph-path-controls"><label class="graph-field"><span class="graph-field-label">From</span><select id="graphPathFrom"></select></label><label class="graph-field"><span class="graph-field-label">To</span><select id="graphPathTo"></select></label><button type="button" class="graph-fit" id="graphPathFind">Find path</button><button type="button" class="graph-fit" id="graphPathClear" hidden>Clear path</button></div><p class="graph-path-status" id="graphPathStatus" role="status" aria-live="polite"></p></details>`)
	b.WriteString(`<details class="graph-menu graph-export"><summary class="graph-menu-summary">Export</summary><div class="graph-menu-panel graph-menu-end">`)
	b.WriteString(`<button type="button" class="graph-menu-item" id="graphDownload">Download JSON</button>`)
	b.WriteString(`<a class="graph-menu-item graph-raw" href="`)
	b.WriteString(template.HTMLEscapeString(base + "graph.json"))
	b.WriteString(`">Open raw JSON</a>`)
	b.WriteString(`</div></details>`)
	b.WriteString(`</div></div>`)
	b.WriteString(`<p class="graph-status" id="graphStatus" role="status">Loading the graph...</p>`)
	b.WriteString(`<button type="button" class="graph-log-toggle" hidden></button>`)
	b.WriteString(`<div class="graph-trust-legend" id="graphTrustLegend" hidden><span class="trust-key trust-human">Human-reviewed</span><span class="trust-key trust-machine">Machine-confirmed</span><span class="trust-key trust-unverified">Unverified</span><span class="trust-key trust-stale">Stale / drifted</span></div>`)
	b.WriteString(`<div class="graph-main">`)
	b.WriteString(`<div class="graph-canvas"><svg id="graphSvg" viewBox="0 0 1000 700" role="group" aria-labelledby="graphTitle graphDesc" preserveAspectRatio="xMidYMid meet">`)
	b.WriteString(`<title id="graphTitle">Knowledge graph</title><desc id="graphDesc">Wikis, pages and tags as nodes. Drag a node to move it, scroll to zoom, drag the background to pan, and use the arrow keys to move between nodes.</desc>`)
	b.WriteString(`<g id="graphEdges"></g><g id="graphNodes"></g><g id="graphSectionLayer" aria-hidden="true"></g></svg>`)
	b.WriteString(`<div class="graph-canvas-tools"><button type="button" class="graph-fit" id="graphFit" aria-label="Fit the graph to the view">Fit</button>`)
	b.WriteString(`<a class="graph-fit" id="graphClearFocus" href="`)
	b.WriteString(template.HTMLEscapeString(base + "graph.html"))
	b.WriteString(`" hidden>Show all</a></div></div>`)
	b.WriteString(`<aside class="graph-list" id="graphList" aria-label="List view" data-no-heading-anchor>`)
	b.WriteString(`<div class="graph-list-head"><h2>List view</h2><p class="graph-list-status" id="graphListStatus">Loading the graph...</p></div>`)
	b.WriteString(`<section class="graph-list-section" aria-labelledby="graphListNodesTitle"><h3 id="graphListNodesTitle">Nodes</h3><ul class="graph-list-nodes" id="graphListNodes" role="list"></ul></section>`)
	b.WriteString(`<section class="graph-list-section" aria-labelledby="graphListEdgesTitle"><h3 id="graphListEdgesTitle">Edges</h3><ul class="graph-list-edges" id="graphListEdges" role="list"></ul></section>`)
	b.WriteString(`</aside></div>`)
	b.WriteString(`<aside class="graph-details" id="graphDetails" aria-live="polite" hidden></aside>`)
	b.WriteString(`</div>`)
	b.WriteString(`<noscript><p class="graph-noscript">The graph needs JavaScript. The raw catalogue is available at <a href="`)
	b.WriteString(template.HTMLEscapeString(base + "graph.json"))
	b.WriteString(`">graph.json</a>.</p></noscript>`)
	if len(inline) > 0 {
		b.WriteString(`<script type="application/json" id="graphData">`)
		b.Write(inline)
		b.WriteString(`</script>`)
	}
	b.WriteString(`<script src="`)
	b.WriteString(template.HTMLEscapeString(base + "graph.js?v=" + r.AssetVersion()))
	b.WriteString(`" defer></script>`)
	return b.String()
}

// graphCollision reports a file in a bundle root that owns the graph view's
// path. The view reserves graph.html, so a graph.md page or a static file of
// that name would be overwritten; the render fails instead and names the file,
// before any output is built.
func graphCollision(dir string) error {
	for _, name := range []string{"graph.md", "graph.html"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			return fmt.Errorf("the graph view needs graph.html, which collides with %s; rename that file", name)
		}
	}
	return nil
}

// writeGraphPage renders the view as graph.html in dir. A page or static file
// already at that path is a collision: replacing a reader's page silently would
// be worse than failing the render and naming the path.
func (r *Renderer) writeGraphPage(dir string, inline []byte) error {
	target := filepath.Join(dir, "graph.html")
	if _, err := os.Stat(target); err == nil {
		return fmt.Errorf("the graph view needs graph.html, which is already occupied; rename that file")
	}
	body, err := r.RenderGraphPage(inline)
	if err != nil {
		return err
	}
	return os.WriteFile(target, []byte(body), 0o644)
}

// markdownTarget reports whether href names a Markdown file, which is what
// makes a link a page edge. A fragment or query is ignored; external,
// protocol-relative and fragment-only links are not Markdown targets.
func markdownTarget(href string) bool {
	if strings.Contains(href, "://") || strings.HasPrefix(href, "//") ||
		strings.HasPrefix(href, "mailto:") || strings.HasPrefix(href, "tel:") ||
		strings.HasPrefix(href, "#") {
		return false
	}
	target, _, _ := strings.Cut(href, "#")
	target, _, _ = strings.Cut(target, "?")
	return strings.HasSuffix(target, ".md")
}

// graphTarget returns the page slug a rewritten link points at. Only a URL under
// this render's base that ends in .html is a page: an external link, a /repo/
// target and an in-bundle asset each fail the prefix or the suffix.
func (r *Renderer) graphTarget(dest string) (string, bool) {
	base := r.urlBase()
	if !strings.HasPrefix(dest, base) {
		return "", false
	}
	slug := strings.TrimPrefix(dest, base)
	if i := strings.IndexAny(slug, "?#"); i >= 0 {
		slug = slug[:i]
	}
	if !strings.HasSuffix(slug, ".html") {
		return "", false
	}
	slug = decodePathTarget(strings.TrimSuffix(slug, ".html"))
	if slug == "" || strings.HasPrefix(slug, "..") {
		return "", false
	}
	return slug, true
}

// mergeGraph appends src to dst, labelling every node with its wiki and
// prefixing every ID with key, the wiki's path under the tree root. IDs are
// unique only within a wiki, so the prefix keeps two wikis' page and tag nodes
// apart. Node URLs already carry the wiki's base and are left alone. An empty
// key is not a wiki of a tree and is refused, so a caller cannot merge two
// wikis into one ID space.
func mergeGraph(dst, src *GraphIndex, site, key string) {
	if len(src.Nodes) == 0 || key == "" {
		return
	}
	if dst.Version == 0 {
		dst.Version = graphVersion
	}
	prefix := key + ":"
	for i := range src.Nodes {
		src.Nodes[i].Site = site
		src.Nodes[i].SiteKey = key
		src.Nodes[i].ID = prefix + src.Nodes[i].ID
	}
	for i := range src.Edges {
		src.Edges[i].From = prefix + src.Edges[i].From
		src.Edges[i].To = prefix + src.Edges[i].To
	}
	dst.Nodes = append(dst.Nodes, src.Nodes...)
	dst.Edges = append(dst.Edges, src.Edges...)
}

// crossWikiLinks returns the link edges from this wiki to pages in sibling
// wikis, already named with aggregate IDs, and the links into a path that no
// wiki owns. A link to a missing page of a wiki that does exist is caught later,
// by appendCrossWikiEdges, once every wiki has rendered. The tree keeps the
// edges separate from the wiki's own graph, because a per-wiki catalogue must
// not name a node that it does not contain. A broken link names its source with
// the wiki's own page ID; the tree adds the namespace when it aggregates.
func (r *Renderer) crossWikiLinks(wikis map[string]bool) ([]GraphEdge, []HealthLink) {
	if !r.nested || r.siteRel == "" {
		return nil, nil
	}
	var edges []GraphEdge
	var broken []HealthLink
	seen := make(map[string]bool)
	for _, s := range r.sections {
		for _, p := range s.Pages {
			from := r.siteRel + ":" + pageNodeID(p.Slug)
			for _, l := range p.links {
				if l.BrokenCross != "" {
					broken = append(broken, HealthLink{From: pageNodeID(p.Slug), To: l.BrokenCross, Text: l.Text})
					continue
				}
				if l.Cross == "" {
					continue
				}
				key, slug, ok := splitTreeTarget(l.Cross, wikis)
				if !ok || key == r.siteRel {
					continue
				}
				to := key + ":" + pageNodeID(slug)
				if to == from {
					continue
				}
				dedupe := from + "\x00" + to + "\x00" + l.Anchor
				if seen[dedupe] {
					continue
				}
				seen[dedupe] = true
				edges = append(edges, GraphEdge{
					From:   from,
					To:     to,
					Kind:   "link",
					Anchor: l.Anchor,
					Text:   l.Text,
				})
			}
		}
	}
	return edges, broken
}

// splitTreeTarget names the wiki that owns a tree-relative page path and the
// page slug inside it. A nested wiki key wins over its parent group, so a
// path under clients/example/strategy belongs to that wiki rather than to a
// group of the same prefix.
func splitTreeTarget(target string, wikis map[string]bool) (string, string, bool) {
	best := ""
	for key := range wikis {
		if key == "" {
			continue
		}
		if !strings.HasPrefix(target, key+"/") {
			continue
		}
		if len(key) > len(best) {
			best = key
		}
	}
	if best == "" {
		return "", "", false
	}
	slug := strings.TrimPrefix(target, best)
	slug = strings.TrimPrefix(slug, "/")
	if slug == "" {
		slug = "index"
	}
	return best, slug, true
}

// appendCrossWikiEdges adds the tree's cross-wiki edges once every wiki has
// rendered. An edge whose target wiki was skipped is dropped, so the aggregate
// never names a node that is absent from the output.
func (r *Renderer) appendCrossWikiEdges() {
	if len(r.crossEdges) == 0 {
		return
	}
	nodes := make(map[string]bool, len(r.aggregatedGraph.Nodes))
	for _, n := range r.aggregatedGraph.Nodes {
		nodes[n.ID] = true
	}
	seen := make(map[string]bool, len(r.aggregatedGraph.Edges))
	for _, e := range r.aggregatedGraph.Edges {
		seen[e.From+"\x00"+e.To+"\x00"+e.Anchor] = true
	}
	for _, e := range r.crossEdges {
		if !nodes[e.From] {
			continue
		}
		if !nodes[e.To] {
			r.crossBroken = append(r.crossBroken, HealthLink{From: e.From, To: e.To, Text: e.Text})
			continue
		}
		key := e.From + "\x00" + e.To + "\x00" + e.Anchor
		if seen[key] {
			continue
		}
		seen[key] = true
		r.aggregatedGraph.Edges = append(r.aggregatedGraph.Edges, e)
	}
}
