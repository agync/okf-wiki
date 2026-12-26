package wiki

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"gopkg.in/yaml.v3"
)

// errVendorRuntime marks a deployment-wide diagram runtime problem. A tree
// render treats it as fatal rather than skipping one wiki, because every wiki
// with a diagram would fail the same way.
var errVendorRuntime = errors.New("diagram runtime")

// Section is a top-level content directory.
type Section struct {
	ID    string // directory name ("" for the bundle root)
	Title string // display title
	Pages []Page
}

// Page is one rendered document.
type Page struct {
	// hasGallery is set while the page is walked, so the template can load the
	// gallery client only on pages that carry one.
	hasGallery bool
	Section    string
	Slug       string // relative path without extension, e.g. hosts/example
	// Synthetic is set on a page the renderer builds itself, such as a tag
	// listing. It has no Markdown source in the bundle, so it offers nothing to
	// download.
	Synthetic bool
	Title     string
	// Nav overrides the label the sidebar shows for this page. A body title can
	// be a full sentence while the rail needs a few words, so frontmatter sets
	// this without changing the page itself.
	Nav string
	// Order places the page within its section; HasOrder keeps an explicit 0
	// distinct from an unset frontmatter field.
	Order    int
	HasOrder bool
	Kicker   string
	// TitleHTML is trusted H1 markup, set only by synthetic pages the
	// renderer builds itself. Frontmatter titles stay plain strings.
	TitleHTML   string
	Type        string
	Description string
	Status      string
	Tags        []string
	StaleAfter  string
	// Date is the frontmatter date as written. Only a log entry reads it; see
	// logDate.
	Date         string
	Sources      []Source
	GeneratedAt  string
	GeneratedBy  string
	Verified     []Verification
	TrustTier    string
	Resource     string
	SupersededBy string
	Contract     ComputationContract
	Body         string // rendered HTML, H1 still present; RenderPage strips it
	TOC          []TOCEntry
	searchChunks []rawSearchChunk
	sourceHash   string
	// Watches holds optional x-watches repo-relative globs used by code-drift checks.
	Watches []string
	// AppliesTo holds optional applies_to / x-applies-to globs for rule matching.
	AppliesTo []string
	// ruleText keeps the verbatim Markdown body (without frontmatter) only for rule pages.
	ruleText string
	// headingIDs records every heading anchor id emitted for the page (including
	// generated sections such as Sources) for in-bundle fragment validation.
	headingIDs map[string]bool
	// selfAnchors records fragment-only or same-page anchor links for validation.
	selfAnchors []string
	// footnoteUnmatched holds footnote labels that matched no sources[].id when
	// the page declares a sources list.
	footnoteUnmatched []string
	// sourceDuplicateIDs holds repeated sources[].id values declared in frontmatter.
	sourceDuplicateIDs []string
	rawBody            []byte
	// links are the page's in-bundle Markdown links, in document order, with
	// the heading anchor of the section they sit in. The graph catalogue is
	// built from them; rendering itself only needs the rewritten href.
	links []pageLink
}

// TOCEntry is a level-two heading in the page body. Deeper headings are link
// targets but never navigation entries, so the level needs no recording.
type TOCEntry struct {
	ID   string
	Text string
}

// Renderer renders an OKF bundle.
type Renderer struct {
	md           goldmark.Markdown
	cfg          Config
	theme        *Theme
	sections     []Section
	specs        []sectionSpec
	generatedAt  string
	assetVersion string
	// skipped records wikis in a tree that could not be read, so one bad bundle
	// is reported and left out rather than failing the whole render. A tree
	// assembled from linked checkouts is exactly where a stale link lands, and
	// taking every wiki down for one is worse than publishing the rest.
	skipped []SkippedSite
	// titleWarnings holds the pages whose title cannot work as a name. A tree
	// gathers one list from its wikis as they render.
	titleWarnings []TitleWarning
	// galleryWarnings holds the gallery items a render could not honour
	// exactly. Like titleWarnings, a tree gathers one list from its wikis.
	galleryWarnings []GalleryWarning
	// frontmatterWarnings holds entries and fields ignored because they have an
	// invalid shape or lack a required key.
	frontmatterWarnings []FrontmatterWarning
	okfVersion          string
	bundleLicense       string
	rootFallback        bool
	fileSet             map[string]bool
	// nested marks a renderer for one wiki inside a multi-site tree. It shares
	// the tree's theme, and it does not write the root redirect, which would
	// otherwise point the whole tree at whichever wiki rendered last.
	nested bool
	// searchBase is the URL prefix the search index is fetched from. It is the
	// renderer's own base for a single bundle; for a wiki or a group of a
	// multi-site tree it is the tree base, where one aggregate index spans every
	// wiki. The page carries it as window.__WIKI_SEARCH.
	searchBase string
	// graphPage marks the synthetic view page, so the shell widens the content
	// column and the header control reads as current. Only the graph page's
	// shell sets it.
	graphPage bool
	// digestPage marks the synthetic digest view page.
	digestPage bool
	// aggregated collects the search index of a tree render, wiki by wiki, so
	// the whole tree gets one index at its base.
	aggregated SearchIndex
	// aggregatedGraph collects the graph of a tree render the same way, with
	// each wiki's node IDs namespaced by its path.
	aggregatedGraph GraphIndex
	// aggregatedPages collects the agent manifest of a tree render, with each
	// wiki's page IDs namespaced by its path.
	aggregatedPages []AgentPage
	// treeSites names every wiki a tree render published, in render order, for
	// the tree-base llms.txt router.
	treeSites []agentSiteLink
	// previousPages is the manifest already in the output directory before this
	// render. It feeds changes.json; a first render has no previous pages.
	previousPages []AgentPage
	// previousSitePages is the same manifest for each wiki of a tree, keyed by
	// its path, so a per-wiki changes.json compares against that wiki.
	previousSitePages map[string][]AgentPage
	// pendingHealth holds a wiki's health report until every wiki of the tree has
	// rendered, when a broken cross-wiki link is finally known. Only a wiki below
	// the tree root sets it; RenderSites writes the file.
	pendingHealth *siteHealth
	// siteHealths collects those reports in render order.
	siteHealths []siteHealth
	// treeWikis is the set of wiki paths in a tree render. Cross-wiki links
	// resolve against it after each wiki has loaded.
	treeWikis map[string]bool
	// crossEdges holds namespaced edges from one wiki to another until every
	// wiki has rendered and their target nodes can be checked.
	crossEdges []GraphEdge
	// crossBroken records a cross-wiki link whose target wiki or page was not
	// rendered, so the health report can name a real dead link.
	crossBroken []HealthLink
	// treeFindings collects page-level check findings across a multi-site tree.
	treeFindings []CheckFinding
	// aggregatedRules collects rule pages across a multi-site tree.
	aggregatedRules []RuleEntry
	// backlinks indexes recorded page links by target slug for the Connections
	// panel, grouped by the page they came from. It is built once, after the
	// pages are loaded.
	backlinks      map[string][]backlinkSource
	backlinksReady bool
	// treeBase, siteRel, siteTitle and siteTrail describe a page's place in a
	// multi-site tree. treeBase is the tree index's URL prefix, empty for a
	// single bundle, so the brand and the breadcrumb trail mean "the deployment
	// home" only when there is a tree. siteRel is the page's wiki or group path
	// under the tree root ("" for the root), siteTitle its display title, and
	// siteTrail the folder crumbs from the tree root down to it. groupIndex
	// marks a page that is a generated group index rather than a wiki page.
	treeBase        string
	siteRel         string
	siteTitle       string
	siteDescription string
	siteTrail       []treeCrumb
	groupIndex      bool
	// noBundle suppresses the archive control on a page whose render root
	// holds no archive: the tree's graph view, written at the tree base, which
	// is a group rather than a wiki.
	noBundle bool

	// Render caches, populated on first use inside this renderer. A render
	// runs every page through RenderPage, so values derived from the bundle
	// must not be recomputed once per page.
	quickLinksCache  string
	quickLinksReady  bool
	neighborCache    map[string]*neighborCacheEntry
	tagListingsCache []tagListing
	tagListingsReady bool
	logEntriesCache  []datedLogEntry
	logEntriesReady  bool
}

type neighborCacheEntry struct {
	prev *PageLink
	next *PageLink
}

// SkippedSite is one wiki a tree render left out, with the reason.
type SkippedSite struct {
	// Rel is the wiki's path under the tree root.
	Rel string
	// Err is why it could not be read.
	Err error
}

// New builds a renderer for the bundle described by cfg.
func New(cfg Config) (*Renderer, error) {
	if cfg.Content == "" {
		return nil, fmt.Errorf("content directory is required")
	}
	if cfg.Offline && cfg.Repo != "" {
		return nil, fmt.Errorf("offline mode cannot serve a repository mount; drop --repo")
	}
	if cfg.Offline && strings.TrimSpace(cfg.MCPURL) != "" {
		return nil, fmt.Errorf("offline mode has no server; drop --mcp-url")
	}
	mcpURL, err := ValidateMCPURL(cfg.MCPURL)
	if err != nil {
		return nil, err
	}
	cfg.MCPURL = mcpURL
	if cfg.Offline {
		cfg.InlineGraph = true
	}
	if err := cfg.Brand.validate(); err != nil {
		return nil, err
	}
	if err := validateLang(cfg.Lang); err != nil {
		return nil, err
	}
	theme, err := ResolveTheme(cfg.ThemeDir)
	if err != nil {
		return nil, err
	}
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM, extension.Footnote),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(
			html.WithUnsafe(),
			renderer.WithNodeRenderers(util.Prioritized(newCustomRenderer(), 500)),
		),
	)
	r := &Renderer{
		md:           md,
		cfg:          cfg,
		theme:        theme,
		generatedAt:  time.Now().UTC().Format("2006-01-02"),
		assetVersion: theme.AssetVersion(),
	}
	// In multi-site mode the content directory is a tree, not a bundle: the
	// tree is walked and each wiki loaded as it is rendered, so loading the
	// root as one bundle here would splice every wiki into one site.
	if !cfg.MultiSite {
		if err := r.load(cfg.Content); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// Version returns the OKF specification version, not the binary's own version.
func (r *Renderer) Version() string { return okfVersionLabel }

// GeneratedAt returns the render date, formatted 2006-01-02 in UTC.
func (r *Renderer) GeneratedAt() string { return r.generatedAt }

func (r *Renderer) AssetVersion() string { return r.assetVersion }

func (r *Renderer) activeMCPURL() string {
	if r.cfg.Offline {
		return ""
	}
	return r.cfg.MCPURL
}

func (r *Renderer) Theme() *Theme { return r.theme }

// Sections returns the sections in render order, with empty sections omitted.
func (r *Renderer) Sections() []Section { return r.sections }

// RenderAll renders every page into <out>/<base>/ and writes the resolved theme.
//
// The site is built beside its destination and renamed into place, so a render
// never exposes a directory with files missing. Only a single bundle swaps its
// own directory; a multi-site tree swaps the output root through RenderSites.
func (r *Renderer) RenderAll(out string) error {
	if err := graphCollision(r.cfg.Content); err != nil {
		return err
	}
	if err := agentCollision(r.cfg.Content); err != nil {
		return err
	}
	if r.cfg.Bundle {
		if err := bundleCollision(r.cfg.Content); err != nil {
			return err
		}
	}
	site, err := r.cfg.SiteDir(out)
	if err != nil {
		return err
	}
	previous, err := readAgentPages(site)
	if err != nil {
		return err
	}
	r.previousPages = previous
	return swapDir(site, func(tmp string) error {
		return r.renderInto(out, tmp)
	})
}

// renderInto builds the site into site, which is a temporary directory the swap
// helper will rename. out is kept for the root redirect, which belongs to the
// output root rather than to the site directory.
func (r *Renderer) renderInto(out, site string) error {
	if err := os.MkdirAll(site, 0o755); err != nil {
		return err
	}
	occupied := map[string]bool{}
	for _, s := range r.sections {
		for _, p := range s.Pages {
			rel := p.Slug + ".html"
			if p.Slug == s.ID {
				rel = s.ID + "/index.html"
			}
			occupied[rel] = true
			dst := filepath.Join(site, filepath.Dir(rel))
			if err := os.MkdirAll(dst, 0o755); err != nil {
				return err
			}
			// Render before writing, so a theme that fails against the data
			// leaves no half-written page behind.
			body, err := r.RenderPage(p)
			if err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(site, rel), []byte(body), 0o644); err != nil {
				return err
			}
		}
	}

	// Tag pages live under tags/, a namespace no section may already occupy.
	// Overwriting a real page there would trade it for a listing silently,
	// so a collision fails the render and names both claimants.
	listings := r.tagListings()
	for _, t := range listings {
		rel := filepath.Join("tags", t.Slug+".html")
		if occupied[rel] {
			return fmt.Errorf("tag %q collides with a page at %s", t.Display, rel)
		}
		occupied[rel] = true
		if err := os.MkdirAll(filepath.Join(site, "tags"), 0o755); err != nil {
			return err
		}
		body, err := r.RenderTagPage(t, listings)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(site, rel), []byte(body), 0o644); err != nil {
			return err
		}
	}

	if err := r.theme.WriteTo(site); err != nil {
		return err
	}
	if err := copyBundleFiles(r.cfg.Content, site); err != nil {
		return err
	}
	// The whole bundle, beside the pages that came from it, so a reader can
	// take the wiki away as one file. A wiki of a tree writes its own archive
	// at its own path, the same way it writes its own pages.
	if r.cfg.Bundle {
		if err := r.writeBundle(site); err != nil {
			return err
		}
	}
	// Only a bundle that actually has a diagram needs the runtime. A missing
	// vendor directory is an error in that case, since the browser would
	// otherwise fetch mermaid from a public CDN and the render is not offline.
	// A bundle with a diagram needs the runtime copied, or the browser reaches
	// for the CDN. An offline render also needs the classic build, because a
	// module cannot be imported from file://.
	// Charts have one classic bundle for every mode, so it is required
	// whenever a vendor directory is in play. Each runtime is copied only when
	// some page uses it.
	need := vendorNeeds{mermaid: r.hasMermaid(), charts: r.hasCharts()}
	if need.mermaid || need.charts {
		if need.mermaid && r.cfg.Offline {
			if _, err := os.Stat(filepath.Join(r.cfg.VendorDir, "mermaid-bundle.min.js")); err != nil {
				return fmt.Errorf("%w: offline diagram pages need vendor/mermaid-bundle.min.js; run make vendor or point --vendor at a directory holding both bundles: %v", errVendorRuntime, err)
			}
		}
		if need.charts && (r.cfg.Offline || r.cfg.VendorDir != "") {
			if _, err := os.Stat(filepath.Join(r.cfg.VendorDir, "vega-bundle.min.js")); err != nil {
				return fmt.Errorf("%w: chart pages need vendor/vega-bundle.min.js; run make vendor or point --vendor at a directory holding it: %v", errVendorRuntime, err)
			}
		}
		if err := copyVendor(r.cfg.VendorDir, filepath.Join(site, "vendor"), r.cfg.Offline, need); err != nil {
			return err
		}
	}

	index, err := r.SearchIndexJSON()
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(site, "search-index.json"), index, 0o644); err != nil {
		return err
	}
	if r.cfg.Offline {
		if err := writeJSData(site, "search-index.js", "__WIKI_SEARCH_INDEX", index); err != nil {
			return err
		}
	}

	content, err := r.SearchContentJSON()
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(site, "search-content.json"), content, 0o644); err != nil {
		return err
	}
	if r.cfg.Offline {
		if err := writeJSData(site, "search-content.js", "__WIKI_SEARCH_CONTENT", content); err != nil {
			return err
		}
	}

	report := r.Check(CheckOptions{Repo: r.cfg.Repo})
	builtGraph := r.buildGraphWithDrifted(driftedSlugsFromReport(report))
	graph, err := graphJSON(builtGraph)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(site, "graph.json"), graph, 0o644); err != nil {
		return err
	}

	// Every wiki publishes the agent surface at its own base, so a client can be
	// pointed at one wiki of a tree. The tree base also writes an aggregate page
	// table and a router to these files.
	title := r.siteTitle
	if title == "" {
		title = r.cfg.Brand.Title
	}
	pages := r.agentPagesAt(r.agentURLBase())
	r.crossEdges, r.crossBroken = r.crossWikiLinks(r.treeWikis)
	if err := r.writeAgentFiles(site, title, r.siteDescription, r.generatedAt, pages); err != nil {
		return err
	}
	if err := writeRulesIndex(site, r.BuildRulesIndex(pages)); err != nil {
		return err
	}
	if err := writeAgentChanges(site, r.previousPages, pages, r.generatedAt); err != nil {
		return err
	}
	// A wiki of a tree waits for the tree-wide pass: a link into a sibling is
	// only known to be broken once the sibling has rendered. A single bundle and
	// a root wiki have nothing above them.
	if !r.nested || r.siteRel == "" {
		h := buildGraphHealth(builtGraph, pages, r.generatedAt, r.crossBroken...)
		mergeCheckIntoHealth(&h, report)
		if err := writeGraphHealth(site, h); err != nil {
			return err
		}
		if err := r.writeDigest(site, BuildDigest(pages, builtGraph, h, r.generatedAt)); err != nil {
			return err
		}
	} else {
		r.pendingHealth = &siteHealth{rel: r.siteRel, dir: site, pages: pages, graph: builtGraph, report: report}
	}

	// The view is one page at the render root: the bundle base for a single
	// bundle, and the tree base for the root wiki of a tree. A wiki below the
	// root leaves it to the tree, so every header points at one catalogue.
	if !r.nested || r.siteRel == "" {
		var inline []byte
		if r.cfg.InlineGraph {
			inline = graph
		}
		if err := r.graphShell().writeGraphPage(site, inline); err != nil {
			return err
		}
	}

	tags, err := r.TagsJSON()
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(site, "tags.json"), tags, 0o644); err != nil {
		return err
	}
	if r.cfg.Offline {
		if err := writeJSData(site, "tags.js", "__WIKI_TAGS", tags); err != nil {
			return err
		}
	}

	// theme.json in the output records which layer produced the site.
	manifest, err := r.theme.describe(r.urlBase())
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(site, "theme.json"), manifest, 0o644); err != nil {
		return err
	}

	// A root-level redirect, so serving the output directory lands on the wiki
	// whatever the base is.
	return r.writeRootRedirect(out)
}

// writeRootRedirect points the output root at the base, so serving the output
// directory lands on the wiki. It is skipped when the site is already the output
// root, which is what base "/" produces: the wiki's own index.html sits there,
// and a redirect would replace the home page with a self-redirect. A wiki nested
// in a multi-site tree never writes it either: the tree owns the output root.
func (r *Renderer) writeRootRedirect(out string) error {
	base := r.cfg.base()
	site, err := r.cfg.SiteDir(out)
	if err != nil {
		return err
	}
	if r.nested || filepath.Clean(site) == filepath.Clean(out) {
		return nil
	}
	target := base
	if r.cfg.Offline {
		// A file:// directory URL is a listing, so point at the index file.
		target = strings.TrimPrefix(base, "/") + "index.html"
	}
	redirect := `<!DOCTYPE html><html lang="` + r.cfg.lang() + `"><head><meta charset="utf-8">` +
		`<meta http-equiv="refresh" content="0; url=` + target + `"><title>` +
		htmlEscape(r.cfg.Brand.Title) + `</title></head>` +
		`<body><a href="` + target + `">` + htmlEscape(r.cfg.Brand.Title) + `</a></body></html>`
	return os.WriteFile(filepath.Join(out, "index.html"), []byte(redirect), 0o644)
}

// writeJSData writes a JSON catalogue as a classic script that assigns it to
// window.<global>. Offline pages load these with a script tag, because fetch
// cannot read a sibling file from file://.
func writeJSData(dir, name, global string, data []byte) error {
	js := append([]byte("window."+global+" = "), data...)
	js = append(js, []byte(";\n")...)
	return os.WriteFile(filepath.Join(dir, name), js, 0o644)
}

// load builds sections from the directories directly under root, plus a
// top-level section for the root Markdown files. It is one level deep, so a
// page in a nested directory is dropped without a word.
func (r *Renderer) load(root string) error {
	_, files, err := bundleFiles(root)
	if err != nil {
		return err
	}
	r.fileSet = make(map[string]bool, len(files))
	for _, rel := range files {
		r.fileSet[rel] = true
	}
	if r.fileExists("index.md") {
		if raw, err := os.ReadFile(filepath.Join(root, "index.md")); err == nil {
			fm, _ := splitFrontmatter(raw)
			r.okfVersion = strings.TrimSpace(fm.OKFVersion)
			r.bundleLicense = strings.TrimSpace(fm.License)
			r.rootFallback = allowsRootFallback(r.okfVersion)
			if r.siteTitle == "" {
				r.siteTitle = strings.TrimSpace(fm.Title)
			}
			if r.siteDescription == "" {
				r.siteDescription = strings.TrimSpace(fm.Description)
			}
		} else {
			r.rootFallback = allowsRootFallback("")
		}
	} else {
		r.rootFallback = allowsRootFallback("")
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	var present []string
	for _, d := range entries {
		// A dot-directory is not a section, the same as it is not content.
		if d.IsDir() && !strings.HasPrefix(d.Name(), ".") {
			present = append(present, d.Name())
		}
	}
	r.specs = orderedSectionIDs(parseSections(r.cfg.Brand.Sections), present)

	for _, spec := range r.specs {
		if spec.ID == "" {
			if err := r.loadTopLevel(root, spec.Title); err != nil {
				return err
			}
			continue
		}
		dir := filepath.Join(root, spec.ID)
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			continue
		}
		if !insideRoot(root, dir) {
			continue
		}
		sec, err := r.loadSection(dir, spec.ID, spec.Title)
		if err != nil {
			return err
		}
		if len(sec.Pages) > 0 {
			r.sections = append(r.sections, sec)
		}
	}
	r.checkTitles()
	return nil
}

func (r *Renderer) loadTopLevel(root, title string) error {
	sec := Section{ID: "", Title: title}
	files, err := markdownFiles(root)
	if err != nil {
		return err
	}
	for _, f := range files {
		rel, err := filepath.Rel(root, f)
		if err != nil {
			return err
		}
		if strings.ContainsRune(filepath.ToSlash(rel), '/') {
			continue
		}
		base := strings.TrimSuffix(filepath.Base(f), ".md")
		p, keep, err := r.parsePage("", base, f)
		if err != nil {
			return err
		}
		if keep {
			sec.Pages = append(sec.Pages, p)
		}
	}
	if len(sec.Pages) > 0 {
		sortSectionPages(sec.Pages, "index", func(a, b Page) bool {
			return a.Slug < b.Slug
		})
		r.sections = append(r.sections, sec)
	}
	return nil
}

// loadSection collects every Markdown file under dir, at any depth. A nested
// directory is not a section of its own: its pages belong to this section and
// carry a slug with the path in it, so guide/setup/install.md under a "guide"
// section is guide/guide/setup/install. The alternative, a one-level glob, drops
// those pages silently while still rewriting links to them, which produces a
// site full of dead links and a render that reports success.
func (r *Renderer) loadSection(dir, id, title string) (Section, error) {
	sec := Section{ID: id, Title: title}
	files, err := markdownFiles(dir)
	if err != nil {
		return sec, err
	}
	for _, f := range files {
		rel, err := filepath.Rel(dir, f)
		if err != nil {
			return sec, err
		}
		slug := path.Join(id, filepath.ToSlash(strings.TrimSuffix(rel, ".md")))
		p, keep, err := r.parsePage(id, slug, f)
		if err != nil {
			return sec, err
		}
		if keep {
			sec.Pages = append(sec.Pages, p)
		}
	}
	sortSectionPages(sec.Pages, id+"/index", func(a, b Page) bool {
		if a.Title != b.Title {
			return a.Title < b.Title
		}
		return a.Slug < b.Slug
	})
	return sec, nil
}

// sortSectionPages orders a section's pages with its index first, then any
// explicit order from frontmatter, lowest first. Unordered pages follow the
// ordered ones and ties fall back to the section's usual order.
func sortSectionPages(pages []Page, indexSlug string, fallback func(a, b Page) bool) {
	sort.Slice(pages, func(i, j int) bool {
		a, b := pages[i], pages[j]
		if a.Slug == indexSlug || b.Slug == indexSlug {
			return a.Slug == indexSlug && b.Slug != indexSlug
		}
		if a.HasOrder || b.HasOrder {
			if !a.HasOrder {
				return false
			}
			if !b.HasOrder {
				return true
			}
			if a.Order != b.Order {
				return a.Order < b.Order
			}
		}
		return fallback(a, b)
	})
}

// pageOrder is the optional frontmatter order. Only a YAML integer sets it;
// another value type leaves the page unordered.
type pageOrder struct {
	Set   bool
	Value int
}

func (o *pageOrder) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.ScalarNode || n.Tag != "!!int" {
		return nil
	}
	var v int
	if err := n.Decode(&v); err != nil {
		return nil
	}
	o.Set = true
	o.Value = v
	return nil
}

// frontmatter holds the OKF v0.3 fields the renderer consumes. An unparsable
// block on a reserved page is not an error: it falls back to its first heading.
type frontmatter struct {
	Title          string                      `yaml:"title"`
	Nav            string                      `yaml:"nav"`
	Order          pageOrder                   `yaml:"order"`
	Type           string                      `yaml:"type"`
	Description    string                      `yaml:"description"`
	Status         string                      `yaml:"status"`
	Tags           stringList                  `yaml:"tags"`
	Resource       string                      `yaml:"resource"`
	StaleAfter     string                      `yaml:"stale_after"`
	SupersededBy   string                      `yaml:"superseded_by"`
	Date           string                      `yaml:"date"`
	Sources        entryList[Source]           `yaml:"sources"`
	Generated      mappingField[generatedInfo] `yaml:"generated"`
	Verified       entryList[Verification]     `yaml:"verified"`
	Runtime        string                      `yaml:"runtime"`
	Parameters     entryList[Parameter]        `yaml:"parameters"`
	Computation    string                      `yaml:"computation"`
	Executor       mappingField[Executor]      `yaml:"executor"`
	Attester       mappingField[Attester]      `yaml:"attester"`
	Watches        stringList                  `yaml:"x-watches"`
	AppliesTo      stringList                  `yaml:"applies_to"`
	XAppliesTo     stringList                  `yaml:"x-applies-to"`
	OKFVersion     string                      `yaml:"okf_version"`
	License        string                      `yaml:"license"`
	hasFrontmatter bool
	parseErr       error
}

// isReservedMarkdown reports a filename with defined OKF meaning at any depth.
func isReservedMarkdown(file string) bool {
	base := filepath.Base(file)
	return base == "index.md" || base == "log.md"
}

func (r *Renderer) parsePage(section, slug, file string) (Page, bool, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return Page{}, false, err
	}
	fm, body := splitFrontmatter(data)
	if !isReservedMarkdown(file) {
		if !fm.hasFrontmatter || fm.parseErr != nil || strings.TrimSpace(fm.Type) == "" {
			return Page{}, false, nil
		}
	}

	if fm.Generated.Invalid {
		r.recordFrontmatterWarning(slug, "generated is not a mapping and was ignored")
	}
	if fm.Executor.Invalid {
		r.recordFrontmatterWarning(slug, "executor is not a mapping and was ignored")
	}
	if fm.Attester.Invalid {
		r.recordFrontmatterWarning(slug, "attester is not a mapping and was ignored")
	}
	warnInvalid := func(name string, count int) {
		if count == 1 {
			r.recordFrontmatterWarning(slug, "1 "+name+" entry could not be read and was ignored")
		} else if count > 1 {
			r.recordFrontmatterWarning(slug, fmt.Sprintf("%d %s entries could not be read and were ignored", count, name))
		}
	}
	warnInvalid("sources", fm.Sources.Invalid)
	warnInvalid("verified", fm.Verified.Invalid)
	warnInvalid("parameters", fm.Parameters.Invalid)

	sources := make([]Source, 0, len(fm.Sources.Items))
	for _, s := range fm.Sources.Items {
		if strings.TrimSpace(s.Resource) == "" {
			r.recordFrontmatterWarning(slug, "sources entry is missing the required resource key")
			continue
		}
		sources = append(sources, s)
	}
	verified := make([]Verification, 0, len(fm.Verified.Items))
	for _, v := range fm.Verified.Items {
		by := strings.TrimSpace(v.By)
		at := strings.TrimSpace(v.At)
		if by == "" || at == "" {
			r.recordFrontmatterWarning(slug, "verified entry is missing the required by or at key")
			continue
		}
		if _, ok := parseOKFTime(at); !ok {
			r.recordFrontmatterWarning(slug, "verified entry has an invalid at timestamp")
			continue
		}
		verified = append(verified, Verification{By: by, At: at})
	}
	params := make([]Parameter, 0, len(fm.Parameters.Items))
	for _, param := range fm.Parameters.Items {
		if strings.TrimSpace(param.Name) == "" || strings.TrimSpace(param.Type) == "" {
			r.recordFrontmatterWarning(slug, "parameters entry is missing the required name or type key")
			continue
		}
		params = append(params, param)
	}
	contract := ComputationContract{
		Runtime:     strings.TrimSpace(fm.Runtime),
		Parameters:  params,
		Computation: strings.TrimSpace(fm.Computation),
	}
	if fm.Executor.Set {
		executor := fm.Executor.Value
		contract.Executor = &executor
	}
	if fm.Attester.Set {
		attester := fm.Attester.Value
		contract.Attester = &attester
	}

	p := Page{
		Section:      section,
		Slug:         slug,
		sourceHash:   contentHash(data),
		Type:         fm.Type,
		Description:  fm.Description,
		Status:       fm.Status,
		Tags:         []string(fm.Tags),
		Resource:     strings.TrimSpace(fm.Resource),
		StaleAfter:   fm.StaleAfter,
		SupersededBy: strings.TrimSpace(fm.SupersededBy),
		Date:         fm.Date,
		Sources:      sources,
		GeneratedAt:  fm.Generated.Value.At,
		GeneratedBy:  fm.Generated.Value.By,
		Verified:     verified,
		TrustTier:    trustTier(fm.Generated.Value.At, verified),
		Contract:     contract,
		Watches:      []string(fm.Watches),
		AppliesTo:    mergeStringLists(fm.AppliesTo, fm.XAppliesTo),
		Title:        fm.Title,
		Nav:          fm.Nav,
	}
	if fm.Order.Set {
		p.Order = fm.Order.Value
		p.HasOrder = true
	}

	doc := r.md.Parser().Parse(text.NewReader(body))
	src := body
	usedIDs := map[string]bool{}
	var h1 string
	// currentAnchor follows the heading the walk has most recently entered, so
	// a link can be recorded against the section a reader finds it in. The H1
	// is skipped like everywhere else, leaving links above the first heading
	// anchored to the page itself.
	currentAnchor := ""
	currentHeading := ""
	var walkErr error
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch nn := n.(type) {
		case *ast.Link:
			href := string(nn.Destination)
			_, targetFrag := splitOrFrag(href)
			targetAnchor := strings.TrimPrefix(targetFrag, "#")
			nn.Destination = []byte(r.linkPath(p.Slug, href))
			if strings.HasPrefix(href, "#") && targetAnchor != "" {
				p.selfAnchors = append(p.selfAnchors, targetAnchor)
			}
			if markdownTarget(href) {
				var text strings.Builder
				collectText(nn, src, &text)
				if to, ok := r.graphTarget(string(nn.Destination)); ok {
					if to == p.Slug {
						if targetAnchor != "" {
							p.selfAnchors = append(p.selfAnchors, targetAnchor)
						}
					} else {
						p.links = append(p.links, pageLink{
							To:           to,
							TargetAnchor: targetAnchor,
							Anchor:       currentAnchor,
							Heading:      currentHeading,
							Text:         strings.TrimSpace(text.String()),
						})
					}
				} else if cross, ok := r.crossWikiTarget(p.Slug, href); ok {
					link := pageLink{
						TargetAnchor: targetAnchor,
						Anchor:       currentAnchor,
						Heading:      currentHeading,
						Text:         strings.TrimSpace(text.String()),
					}
					if _, _, known := splitTreeTarget(cross, r.treeWikis); known {
						link.Cross = cross
					} else if r.cfg.Repo == "" {
						link.BrokenCross = cross
					}
					p.links = append(p.links, link)
				}
			}
		case *ast.Image:
			// An image destination is a file in the bundle, and is copied into
			// the site. Rewriting it the way a link is rewritten is what stops
			// a relative src from pointing at a path that was never written.
			nn.Destination = []byte(r.linkPath(p.Slug, string(nn.Destination)))
		case *ast.Blockquote:
			detectAlert(nn, src)
		case *ast.FencedCodeBlock:
			lang := string(nn.Language(src))
			if lang != chartLang && lang != galleryLang {
				break
			}
			var spec bytes.Buffer
			for i := 0; i < nn.Lines().Len(); i++ {
				line := nn.Lines().At(i)
				spec.Write(line.Value(src))
			}
			if lang == galleryLang {
				// A gallery carries its own warning list rather than failing
				// the render: a bad line or a missing asset is reported and
				// the page still renders, the same as an ordinary dangling
				// prose image.
				html := r.galleryHTML(p.Slug, spec.String())
				if html != "" {
					p.hasGallery = true
				}
				nn.SetAttributeString(galleryAttr, []byte(html))
				break
			}
			html, err := prepareChart(spec.Bytes(), file, r.cfg.Content)
			if err != nil {
				where := file
				if nn.Lines().Len() > 0 {
					// The line before the spec's first line is the opening
					// fence, which is the line reported. The body starts after
					// the frontmatter, so the frontmatter is counted too.
					offset := len(data) - len(body) + nn.Lines().At(0).Start
					where = fmt.Sprintf("%s:%d", file, bytes.Count(data[:offset], []byte("\n")))
				}
				walkErr = fmt.Errorf("%s: %s chart: %w", where, chartLang, err)
				return ast.WalkStop, nil
			}
			nn.SetAttributeString(chartAttr, []byte(html))
		}
		if h := headingText(n, src); h != "" && p.Title == "" && isH1(n) {
			h1 = h
			p.Title = h
		}
		if isHeading(n) && !isH1(n) {
			h := n.(*ast.Heading)
			headingVal := headingText(n, src)
			id := uniqueID(slugify(headingVal), usedIDs)
			h.SetAttribute([]byte("id"), []byte(id))
			currentAnchor = id
			currentHeading = headingVal
			// The table of contents stops at level two. Deeper headings keep
			// their ids as link targets but stay out of the navigation, which
			// is what keeps it short on a deeply nested page.
			if h.Level == 2 {
				p.TOC = append(p.TOC, TOCEntry{ID: id, Text: headingVal})
			}
		}
		return ast.WalkContinue, nil
	})
	if walkErr != nil {
		return Page{}, false, walkErr
	}

	if p.Title == "" {
		p.Title = h1
	}
	if p.Title == "" {
		p.Title = slug
	}
	p.rawBody = body
	// Sources rewrite footnotes and append a section, so they run after the
	// heading walk that assigned ids and before anything reads the tree.
	r.applySources(doc, &p, usedIDs)
	p.rawBody = nil
	if isRulePage(p) {
		p.ruleText = string(body)
	}
	p.headingIDs = usedIDs
	p.searchChunks = extractSearchChunks(doc, src)

	var buf bytes.Buffer
	if err := r.md.Renderer().Render(&buf, src, doc); err != nil {
		return Page{}, false, err
	}
	p.Body = buf.String()
	return p, true, nil
}

func splitFrontmatter(data []byte) (frontmatter, []byte) {
	var fm frontmatter
	var head []byte
	switch {
	case bytes.HasPrefix(data, []byte("---\r\n")):
		head = []byte("---\r\n")
	case bytes.HasPrefix(data, []byte("---\n")):
		head = []byte("---\n")
	default:
		return fm, data
	}
	rest := data[len(head):]
	// The closing fence may carry a trailing newline (\n or \r\n) or sit
	// at the very end of the file; all three are valid. endLength counts the
	// bytes consumed by the fence and the newline after it.
	markers := [][]byte{[]byte("\n---\r\n"), []byte("\n---\n"), []byte("\n---")}
	best := -1
	var marker []byte
	for _, m := range markers {
		i := bytes.Index(rest, m)
		if i < 0 {
			continue
		}
		// A bare trailing fence only counts when it reaches end of file.
		if i+len(m) != len(rest) && bytes.Equal(m, []byte("\n---")) {
			continue
		}
		if best == -1 || i < best {
			best = i
			marker = m
		}
	}
	if best == -1 {
		return fm, data
	}
	fm.hasFrontmatter = true
	fm.parseErr = yaml.Unmarshal(rest[:best], &fm)
	return fm, rest[best+len(marker):]
}

// crossWikiTarget resolves a relative Markdown link that climbs out of this
// wiki to the page's path under the tree root, without the .md suffix. A link
// that stays inside the wiki, leaves the tree, or uses a root-relative path is
// not a cross-wiki target. The tree turns these paths into edges after every
// wiki has rendered.
func (r *Renderer) crossWikiTarget(fromSlug, href string) (string, bool) {
	if !r.nested || r.siteRel == "" {
		return "", false
	}
	if strings.Contains(href, "://") || strings.HasPrefix(href, "/") ||
		strings.HasPrefix(href, "#") || strings.HasPrefix(href, "//") ||
		strings.HasPrefix(href, "mailto:") || strings.HasPrefix(href, "tel:") {
		return "", false
	}
	target, _, _ := strings.Cut(href, "#")
	target, _, _ = strings.Cut(target, "?")
	target = decodePathTarget(target)
	if target == "" || !strings.HasSuffix(target, ".md") {
		return "", false
	}
	tree := path.Clean(path.Join(r.siteRel, path.Dir(fromSlug), target))
	tree = strings.TrimSuffix(tree, ".md")
	if tree == "" || tree == "." || strings.HasPrefix(tree, "..") {
		return "", false
	}
	if tree == r.siteRel || strings.HasPrefix(tree, r.siteRel+"/") {
		return "", false
	}
	return tree, true
}

// linkPath resolves a markdown link from a page slug into a wiki URL. A link
// that stays inside the bundle and ends in .md maps to a rendered HTML page. An
// in-bundle link is written either from the bundle root, "/section/page.md",
// which the authoring convention prefers because it survives the page moving, or
// relative to the page. A target that climbs out of the bundle maps to /repo/,
// which only resolves when a repository root was supplied; with none, the href
// stays as written rather than becoming a dead /repo/ URL.
func (r *Renderer) linkPath(fromSlug, href string) string {
	if strings.Contains(href, "://") || strings.HasPrefix(href, "#") ||
		strings.HasPrefix(href, "//") ||
		strings.HasPrefix(href, "mailto:") || strings.HasPrefix(href, "tel:") {
		return href
	}
	basePart, frag := href, ""
	if i := strings.IndexByte(href, '#'); i >= 0 {
		basePart, frag = href[:i], href[i:]
	}
	pathPart, query := basePart, ""
	if i := strings.IndexByte(basePart, '?'); i >= 0 {
		pathPart, query = basePart[:i], basePart[i:]
	}
	target := decodePathTarget(pathPart)
	if target == "" {
		return href
	}

	if tree, ok := r.crossWikiTarget(fromSlug, href); ok {
		if _, _, known := splitTreeTarget(tree, r.treeWikis); known {
			href = encodeURIPath(tree) + ".html" + query + frag
			if r.cfg.Offline {
				return href
			}
			return r.treeBase + href
		}
	}
	// A leading slash counts from the bundle root, so it does not move with the
	// page. Anything else is relative to the page. Clean clamps a root-relative
	// target at the root, so one can never climb out through a leading slash.
	var clean string
	if strings.HasPrefix(target, "/") {
		clean = strings.TrimPrefix(path.Clean(target), "/")
	} else {
		clean = path.Clean(path.Join(path.Dir(fromSlug), target))
	}

	// A target that climbs out of the bundle is not ours to publish. It can
	// only be reached through a repository mount, so without one the href is
	// left as written rather than pointed at a /repo/ URL nothing serves.
	if strings.HasPrefix(clean, "..") {
		if r.cfg.Repo == "" {
			return href
		}
		repoRel := strings.TrimPrefix(clean, "../")
		if repoRel == "" || strings.HasPrefix(repoRel, "..") {
			return href
		}
		return "/repo/" + encodeURIPath(repoRel) + query + frag
	}
	if strings.HasSuffix(target, "/") {
		if clean == "" || clean == "." {
			return r.urlBase() + "index.html" + query + frag
		}
		return r.urlBase() + encodeURIPath(clean) + "/index.html" + query + frag
	}
	encoded := encodeURIPath(clean)
	if !strings.HasSuffix(clean, ".md") {
		// Every non-Markdown file in the bundle is copied into the site under
		// its own path, so an in-bundle asset resolves like a page does.
		return r.urlBase() + encoded + query + frag
	}
	return r.urlBase() + strings.TrimSuffix(encoded, ".md") + ".html" + query + frag
}

func isHeading(n ast.Node) bool {
	_, ok := n.(*ast.Heading)
	return ok
}

func isH1(n ast.Node) bool {
	h, ok := n.(*ast.Heading)
	return ok && h.Level == 1
}

func headingText(n ast.Node, src []byte) string {
	h, ok := n.(*ast.Heading)
	if !ok {
		return ""
	}
	var b strings.Builder
	for c := h.FirstChild(); c != nil; c = c.NextSibling() {
		collectText(c, src, &b)
	}
	return strings.TrimSpace(b.String())
}

func collectText(n ast.Node, src []byte, b *strings.Builder) {
	switch nn := n.(type) {
	case *ast.Text:
		b.Write(nn.Segment.Value(src))
	case *ast.String:
		b.Write(nn.Value)
	case *ast.CodeSpan:
		for c := nn.FirstChild(); c != nil; c = c.NextSibling() {
			collectText(c, src, b)
		}
	default:
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			collectText(c, src, b)
		}
	}
}

// uniqueID returns a heading id not yet present in taken, and records it.
//
// The obvious approach, counting repeats of one base slug, is not enough.
// "Setup", "Setup", "Setup" and "Setup 2" slugify to setup, setup, setup and
// setup-2, and the second repeat is already numbered setup-2, so the literal
// "Setup 2" heading collides with it. Every candidate has to be checked against
// the ids already emitted, including the suffixed ones, so the sequence is
// setup, setup-2, setup-3, setup-2-2.
func uniqueID(base string, taken map[string]bool) string {
	id := base
	if id == "" {
		// A heading of only punctuation or an emoji slugs to nothing.
		id = "section"
	}
	candidate := id
	for n := 2; taken[candidate]; n++ {
		candidate = fmt.Sprintf("%s-%d", id, n)
	}
	taken[candidate] = true
	return candidate
}

func slugify(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '_':
			b.WriteRune('-')
		}
	}
	res := b.String()
	for strings.Contains(res, "--") {
		res = strings.ReplaceAll(res, "--", "-")
	}
	return strings.Trim(res, "-")
}

// hasMermaid reports whether any page has a diagram in it. The renderer writes
// a mermaid fence through unchanged, as a pre.mermaid block, so the rendered
// body is what to look at.
func (r *Renderer) hasMermaid() bool {
	return r.anyBodyContains(`<pre class="mermaid">`)
}

// hasCharts reports whether any page has a chart in it.
func (r *Renderer) hasCharts() bool {
	return r.anyBodyContains(chartMarker)
}

func (r *Renderer) anyBodyContains(marker string) bool {
	for _, s := range r.sections {
		for _, p := range s.Pages {
			if strings.Contains(p.Body, marker) {
				return true
			}
		}
	}
	return false
}

// vendorNeeds says which client runtimes a site uses, so the vendor copy
// leaves out the ones no page would load.
type vendorNeeds struct {
	mermaid bool
	charts  bool
}

// markdownFiles lists the Markdown files under root, at any depth, as paths
// relative to root. It walks the same list as the site copy and the archive
// export, so a page that renders is a page that also serves and downloads.
func markdownFiles(root string) ([]string, error) {
	_, files, err := bundleFiles(root)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, rel := range files {
		if strings.EqualFold(filepath.Ext(rel), ".md") {
			out = append(out, filepath.Join(root, filepath.FromSlash(rel)))
		}
	}
	return out, nil
}

// copyBundleFiles copies the bundle's files into the site, keeping their paths:
// every non-Markdown file, so an image in a page resolves, and every Markdown
// file, so a page can offer its own source for download. The first is load
// bearing because without it an image ships as a broken link and no error; the
// second is what a reader downloads when they want the Markdown.
//
// It walks the same list as the archive export, so a file that serves is a file
// that downloads, and a symlinked bundle copies like a real one.
func copyBundleFiles(root, dest string) error {
	real, files, err := bundleFiles(root)
	if err != nil {
		return err
	}
	for _, rel := range files {
		if err := copyFile(filepath.Join(real, filepath.FromSlash(rel)), filepath.Join(dest, rel)); err != nil {
			return err
		}
	}
	return nil
}

// resolveRoot returns the path a walk should start from, following a symlink at
// the root. filepath.WalkDir does not follow the root it is handed, so a bundle
// directory that is itself a symlink would be seen as a single non-directory
// entry. Resolving once makes a linked bundle walk like a real one; links below
// the root are followed by the walk itself.
func resolveRoot(root string) (string, error) {
	real, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	return real, nil
}

// copyVendor copies the runtime bundles a site uses into the output.
// It reports a missing directory rather than returning quietly, because the
// runtime falls back to a public CDN in that case and a silent return made an
// offline render look fine while it was not. A bundle with no diagram does not
// need the runtime, so the caller only asks for it when there is one.
func copyVendor(dir, dest string, classic bool, need vendorNeeds) error {
	if dir == "" {
		return nil
	}
	info, err := os.Stat(dir)
	if err != nil {
		return fmt.Errorf("%w: vendor dir %s: no diagram runtime to copy, so the "+
			"browser would fall back to a public CDN and this render is not "+
			"offline: %v", errVendorRuntime, dir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%w: vendor dir %s: not a directory, so no diagram runtime "+
			"is copied and this render is not offline", errVendorRuntime, dir)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() {
			if e.Name() == "node_modules" {
				continue
			}
			if err := copyTree(filepath.Join(dir, e.Name()), filepath.Join(dest, e.Name())); err != nil {
				return err
			}
			continue
		}
		if !isVendorArtifact(e.Name()) {
			continue
		}
		lower := strings.ToLower(e.Name())
		if strings.HasPrefix(lower, "mermaid-bundle.") && !need.mermaid {
			continue
		}
		if strings.HasPrefix(lower, "vega-bundle.") && !need.charts {
			continue
		}
		// An offline page loads the classic build through a script tag; a
		// served page imports the ESM build. Copy only the one it can use.
		if classic && strings.HasSuffix(strings.ToLower(e.Name()), ".mjs") {
			continue
		}
		if !classic && strings.EqualFold(e.Name(), "mermaid-bundle.min.js") {
			continue
		}
		if err := copyFile(filepath.Join(dir, e.Name()), filepath.Join(dest, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

// isVendorArtifact reports whether a vendor file is a runtime artifact, so
// build sources sharing the directory are not published.
func isVendorArtifact(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".mjs", ".wasm", ".css", ".map":
		return true
	case ".js":
		// Only the classic bundles, not their entry sources.
		lower := strings.ToLower(name)
		return strings.HasPrefix(lower, "mermaid-bundle.") || strings.HasPrefix(lower, "vega-bundle.")
	}
	return false
}

func copyTree(src, dest string) error {
	return filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dest, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return copyFile(p, target)
	})
}

func copyFile(src, dest string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func htmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}
