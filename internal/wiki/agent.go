package wiki

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// agentVersion is the schema version of pages.json. It is separate from the
// graph and search versions because an agent manifest can gain a field without
// changing either of those files.
const agentVersion = 1

// AgentManifest is pages.json: the compact page list an agent can fetch before
// choosing what to read. It carries discovery metadata and links, not page
// text, so it stays small beside the search and graph catalogues.
type AgentManifest struct {
	Version     int              `json:"version"`
	OKFVersion  string           `json:"okfVersion,omitempty"`
	Title       string           `json:"title,omitempty"`
	Description string           `json:"description,omitempty"`
	License     string           `json:"license,omitempty"`
	GeneratedAt string           `json:"generatedAt,omitempty"`
	Interfaces  *AgentInterfaces `json:"interfaces,omitempty"`
	Pages       []AgentPage      `json:"pages"`
}

// AgentInterfaces names the machine-readable files and optional endpoints
// published beside pages.json. File paths resolve against the manifest's base.
type AgentInterfaces struct {
	LLMS          string `json:"llms,omitempty"`
	Graph         string `json:"graph,omitempty"`
	SearchIndex   string `json:"searchIndex,omitempty"`
	SearchContent string `json:"searchContent,omitempty"`
	Changes       string `json:"changes,omitempty"`
	Health        string `json:"health,omitempty"`
	Bundle        string `json:"bundle,omitempty"`
	MCP           string `json:"mcp,omitempty"`
}

// AgentPage is one content page in the manifest. URL and MarkdownURL locate the
// rendered page and its source under the manifest's base, absolute online and
// relative offline. ID is the same page node ID the graph uses, namespaced only
// in a tree's aggregate.
type AgentPage struct {
	ID           string               `json:"id"`
	Title        string               `json:"title"`
	Description  string               `json:"description,omitempty"`
	URL          string               `json:"url"`
	MarkdownURL  string               `json:"markdownUrl"`
	Section      string               `json:"section,omitempty"`
	Site         string               `json:"site,omitempty"`
	SiteKey      string               `json:"siteKey,omitempty"`
	Type         string               `json:"type,omitempty"`
	Status       string               `json:"status,omitempty"`
	Resource     string               `json:"resource,omitempty"`
	SupersededBy string               `json:"supersededBy,omitempty"`
	Tags         []string             `json:"tags,omitempty"`
	GeneratedAt  string               `json:"generatedAt,omitempty"`
	GeneratedBy  string               `json:"generatedBy,omitempty"`
	StaleAfter   string               `json:"staleAfter,omitempty"`
	Trust        string               `json:"trust,omitempty"`
	Verified     []Verification       `json:"verified,omitempty"`
	Sources      []Source             `json:"sources,omitempty"`
	Contract     *ComputationContract `json:"contract,omitempty"`
	Watches      []string             `json:"watches,omitempty"`
	ContentHash  string               `json:"contentHash,omitempty"`
	Headings     []AgentHeading       `json:"headings,omitempty"`
}

// AgentHeading is one addressable heading in a page. ID is the rendered anchor,
// so a citation can point at the exact section rather than the page top.
type AgentHeading struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// contentHash is the SHA-256 of a page's Markdown source, including its
// frontmatter. It lets an agent tell whether a cached page is still current
// without comparing the whole text.
func contentHash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// AgentPages returns the content pages of one bundle in render order, with links
// in the form a page of this render uses. Synthetic pages such as tag listings
// and the graph view have no Markdown source, so they are not part of the agent
// manifest.
func (r *Renderer) AgentPages() []AgentPage {
	return r.agentPagesAt(r.urlBase())
}

// agentURLBase is the base the manifest's own links hang off. Online it is the
// wiki's public base, the same as its pages. Offline it is the manifest's own
// directory, because a client resolves a relative link against the file it
// fetched, not against the render root the pages use.
func (r *Renderer) agentURLBase() string {
	if r.cfg.Offline {
		return "./"
	}
	return r.cfg.base()
}

func (r *Renderer) agentPagesAt(base string) []AgentPage {
	pages := []AgentPage{}
	for _, s := range r.sections {
		for _, p := range s.Pages {
			if p.Synthetic {
				continue
			}
			entry := AgentPage{
				ID:           pageNodeID(p.Slug),
				Title:        pageTitle(p),
				Description:  p.Description,
				URL:          base + encodeURIPath(p.Slug) + ".html",
				MarkdownURL:  base + encodeURIPath(p.Slug) + ".md",
				Section:      sectionHeading(s),
				Type:         p.Type,
				Status:       p.Status,
				Resource:     p.Resource,
				SupersededBy: p.SupersededBy,
				Tags:         p.Tags,
				GeneratedAt:  p.GeneratedAt,
				GeneratedBy:  p.GeneratedBy,
				StaleAfter:   p.StaleAfter,
				Trust:        p.TrustTier,
				ContentHash:  p.sourceHash,
				Headings:     agentHeadings(p),
			}
			if len(p.Verified) > 0 {
				entry.Verified = p.Verified
			}
			if len(p.Sources) > 0 {
				entry.Sources = p.Sources
			}
			if !p.Contract.Empty() {
				contract := p.Contract
				entry.Contract = &contract
			}
			if len(p.Watches) > 0 {
				entry.Watches = p.Watches
			}
			pages = append(pages, entry)
		}
	}
	return pages
}

// agentHeadings collects the heading anchors a page exposes, in document order.
// The search chunks already carry every heading the page indexed, including
// levels below the level-two table of contents.
func agentHeadings(p Page) []AgentHeading {
	var out []AgentHeading
	seen := make(map[string]bool)
	for _, chunk := range p.searchChunks {
		if chunk.Heading == "" || chunk.Anchor == "" || seen[chunk.Anchor] {
			continue
		}
		seen[chunk.Anchor] = true
		out = append(out, AgentHeading{ID: chunk.Anchor, Title: chunk.Heading})
	}
	return out
}

func (r *Renderer) agentInterfaces(includeBundle bool) *AgentInterfaces {
	base := r.agentURLBase()
	ifaces := &AgentInterfaces{
		LLMS:          base + "llms.txt",
		Graph:         base + "graph.json",
		SearchIndex:   base + "search-index.json",
		SearchContent: base + "search-content.json",
		Changes:       base + "changes.json",
		Health:        base + "health.json",
		MCP:           r.activeMCPURL(),
	}
	if includeBundle && r.cfg.Bundle {
		ifaces.Bundle = base + bundleName
	}
	return ifaces
}

// AgentJSON returns the compact pages.json manifest.
func (r *Renderer) AgentJSON() ([]byte, error) {
	title, description := r.siteTitle, r.siteDescription
	if title == "" {
		title = r.cfg.Brand.Title
	}
	return r.manifestJSON(r.AgentPages(), title, description, r.generatedAt, true)
}

func (r *Renderer) manifestJSON(pages []AgentPage, title, description, generatedAt string, includeBundle bool) ([]byte, error) {
	if pages == nil {
		pages = []AgentPage{}
	}
	return json.Marshal(AgentManifest{
		Version:     agentVersion,
		OKFVersion:  r.okfVersion,
		Title:       title,
		Description: description,
		License:     r.bundleLicense,
		GeneratedAt: generatedAt,
		Interfaces:  r.agentInterfaces(includeBundle),
		Pages:       pages,
	})
}

type agentLLMSOptions struct {
	MCPURL    string
	HasBundle bool
}

// agentLLMS returns llms.txt for a bundle or one wiki. It is a discovery
// document: brief guidance, published interfaces, and one link per page to the
// Markdown source, grouped by section, with the page's description where one
// exists. It deliberately carries no page text, so an agent can choose a page
// before paying for its content.
func agentLLMS(title, description string, pages []AgentPage, opts agentLLMSOptions) string {
	var b strings.Builder
	writeAgentHeader(&b, title, description)
	if opts.MCPURL != "" {
		fmt.Fprintf(&b, "An MCP server is available at `%s` (read-only JSON-RPC). Prefer its `context_for`, `search_wiki`, `read_section`, `read_page`, `neighbors`, `path`, `suggest_pages`, `changes`, and `health` tools over fetching raw files. Without MCP, fetch the Markdown (.md) links below instead of HTML pages, and use [pages.json](pages.json) to filter pages, resolve heading anchors (`url#anchor`), and check `contentHash` before re-reading.\n\n", opts.MCPURL)
		fmt.Fprintf(&b, "- MCP endpoint: `%s` (read-only JSON-RPC)\n", opts.MCPURL)
	} else {
		b.WriteString("Fetch the Markdown (.md) links below instead of HTML pages. Use [pages.json](pages.json) to filter pages, resolve heading anchors (`url#anchor`), and check `contentHash` before re-reading.\n\n")
	}
	b.WriteString("- [pages.json](pages.json): Page manifest with IDs, tags, status, trust, sources, headings, and content hashes.\n")
	b.WriteString("- [graph.json](graph.json): Structural graph of links, tags, frontmatter path edges, and page order.\n")
	b.WriteString("- [changes.json](changes.json): Pages added, changed, or removed in the latest render.\n")
	b.WriteString("- [health.json](health.json): Broken links, orphans, tag-only pages, cycles, stale pages, and hubs.\n")
	if opts.HasBundle {
		b.WriteString("- [okf-bundle.zip](okf-bundle.zip): Complete source OKF bundle archive.\n")
	}
	b.WriteByte('\n')

	lastSection := "\x00"
	for _, p := range pages {
		if p.Section != lastSection {
			ensureBlankLine(&b)
			fmt.Fprintf(&b, "## %s\n\n", oneLine(p.Section))
			lastSection = p.Section
		}
		line := fmt.Sprintf("- [%s](%s)", escapeLinkText(p.Title), escapeLinkDestination(p.MarkdownURL))
		if desc := oneLine(p.Description); desc != "" {
			line += ": " + desc
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return b.String()
}

// writeAgentHeader writes the H1 and summary blockquote every llms.txt starts
// with.
func writeAgentHeader(b *strings.Builder, title, description string) {
	if strings.TrimSpace(title) == "" {
		title = "Wiki"
	}
	fmt.Fprintf(b, "# %s\n\n", oneLine(title))
	if description = oneLine(description); description != "" {
		fmt.Fprintf(b, "> %s\n\n", description)
	}
}

// writeAgentFiles writes pages.json and llms.txt into one wiki directory. Every
// wiki of a tree writes its own, so a client can be pointed at one wiki.
func (r *Renderer) writeAgentFiles(dir, title, description, generatedAt string, pages []AgentPage) error {
	if err := r.writeAgentManifest(dir, title, description, generatedAt, pages, true); err != nil {
		return err
	}
	opts := agentLLMSOptions{MCPURL: r.activeMCPURL(), HasBundle: r.cfg.Bundle}
	return writeAgentLLMS(dir, agentLLMS(title, description, pages, opts))
}

// writeAgentManifest writes pages.json: the page table without page text.
func (r *Renderer) writeAgentManifest(dir, title, description, generatedAt string, pages []AgentPage, includeBundle bool) error {
	manifest, err := r.manifestJSON(pages, title, description, generatedAt, includeBundle)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "pages.json"), manifest, 0o644)
}

// writeAgentLLMS writes one llms.txt.
func writeAgentLLMS(dir, body string) error {
	return os.WriteFile(filepath.Join(dir, "llms.txt"), []byte(body), 0o644)
}

// agentSiteLink is one rendered wiki of a tree, as the tree-base llms.txt names
// it.
type agentSiteLink struct {
	Rel         string
	Title       string
	Description string
	Pages       int
}

// agentTreeLLMS returns the tree-base llms.txt. It is a router: each line links
// to one wiki's own llms.txt, so an agent reads the page list of the wiki it
// needs rather than every page in the tree. The aggregate pages.json stays
// beside it for a client that wants the whole table at once.
func agentTreeLLMS(title, description string, sites []agentSiteLink, opts agentLLMSOptions) string {
	var b strings.Builder
	writeAgentHeader(&b, title, description)
	if opts.MCPURL != "" {
		fmt.Fprintf(&b, "An MCP server is available at `%s` (read-only JSON-RPC). Prefer its `context_for`, `search_wiki`, `read_section`, `read_page`, `neighbors`, `path`, `suggest_pages`, `changes`, and `health` tools over fetching raw files. Without MCP, start with one wiki's `llms.txt` below rather than the aggregate manifest unless filtering across every wiki, fetch `.md` links instead of HTML, and use `pages.json` for IDs, anchors, and `contentHash` caching.\n\n", opts.MCPURL)
		fmt.Fprintf(&b, "- MCP endpoint: `%s` (read-only JSON-RPC)\n", opts.MCPURL)
	} else {
		b.WriteString("Start with one wiki's `llms.txt` below rather than the aggregate manifest unless filtering across every wiki. Fetch each page's `.md` link instead of HTML, and use `pages.json` for IDs, tags, trust, sources, heading anchors (`url#anchor`), and `contentHash` caching.\n\n")
	}
	b.WriteString("- [pages.json](pages.json): Aggregate page manifest across every wiki (namespaced IDs).\n")
	b.WriteString("- [graph.json](graph.json): Aggregate structural graph across every wiki, including cross-wiki links.\n")
	b.WriteString("- [changes.json](changes.json): Aggregate pages added, changed, or removed in the latest render.\n")
	b.WriteString("- [health.json](health.json): Aggregate structural health, including broken cross-wiki links.\n\n")
	if len(sites) == 0 {
		return b.String()
	}
	b.WriteString("## Wikis\n\n")
	for _, s := range sites {
		count := fmt.Sprintf("%d pages", s.Pages)
		if s.Pages == 1 {
			count = "1 page"
		}
		note := count
		if desc := oneLine(s.Description); desc != "" {
			note = desc + " (" + count + ")"
		}
		dest := escapeLinkDestination(encodeURIPath(s.Rel + "/llms.txt"))
		fmt.Fprintf(&b, "- [%s](%s): %s\n", escapeLinkText(s.Title), dest, note)
	}
	return b.String()
}

// writeTreeAgentFiles writes the tree's aggregate page table and a router to
// each wiki's own agent files at the tree base, after every wiki has rendered.
func (r *Renderer) writeTreeAgentFiles(out string, root *siteNode) error {
	title, description := r.siteMeta(root)
	dir := r.cfg.sitePath(out)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := r.writeAgentManifest(dir, title, description, r.generatedAt, r.aggregatedPages, false); err != nil {
		return err
	}
	opts := agentLLMSOptions{MCPURL: r.activeMCPURL()}
	if err := writeAgentLLMS(dir, agentTreeLLMS(title, description, r.treeSites, opts)); err != nil {
		return err
	}
	rulesIdx := RulesIndex{
		Version:     rulesVersion,
		GeneratedAt: r.generatedAt,
		RenderID:    agentRenderID(r.aggregatedPages),
		Rules:       r.aggregatedRules,
	}
	if err := writeRulesIndex(dir, rulesIdx); err != nil {
		return err
	}
	treeReport := r.treeCheckReport()
	treeHealth := buildGraphHealth(r.aggregatedGraph, r.aggregatedPages, r.generatedAt, r.crossBroken...)
	mergeCheckIntoHealth(&treeHealth, treeReport)
	if err := r.writeDigest(dir, BuildDigest(r.aggregatedPages, r.aggregatedGraph, treeHealth, r.generatedAt)); err != nil {
		return err
	}
	return writeAgentState(dir, r.previousPages, r.aggregatedPages, r.aggregatedGraph, r.generatedAt, treeReport, r.crossBroken...)
}

// agentCollision reports a file in a bundle root that owns a path the agent
// surface needs. Overwriting a reader's llms.txt or pages.json silently would
// be worse than failing the render and naming the file.
func agentCollision(dir string) error {
	for _, name := range []string{"llms.txt", "pages.json", "changes.json", "health.json", "rules.json", "digest.json", "digest.html"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			return fmt.Errorf("the agent surface needs %s in %s, which is already occupied; rename that file", name, dir)
		}
	}
	return nil
}

func ensureBlankLine(b *strings.Builder) {
	if b.Len() > 0 && !strings.HasSuffix(b.String(), "\n\n") {
		b.WriteByte('\n')
	}
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func escapeLinkDestination(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == '%' && i+2 < len(s) && isHexDigit(s[i+1]) && isHexDigit(s[i+2]) {
			b.WriteString(s[i : i+3])
			i += 3
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == ' ' || r == '%' || r == '(' || r == ')' || r == '<' || r == '>' ||
			r == '"' || r == '\\' || r < 0x20 || r == 0x7f {
			for _, c := range []byte(string(r)) {
				fmt.Fprintf(&b, "%%%02X", c)
			}
		} else {
			b.WriteRune(r)
		}
		i += size
	}
	return b.String()
}

func isHexDigit(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

func escapeLinkText(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, "[", `\[`)
	s = strings.ReplaceAll(s, "]", `\]`)
	return s
}

func mergeStringLists(a, b stringList) []string {
	if len(a) == 0 && len(b) == 0 {
		return nil
	}
	out := make([]string, 0, len(a)+len(b))
	seen := make(map[string]bool, len(a)+len(b))
	for _, list := range []stringList{a, b} {
		for _, item := range list {
			item = strings.TrimSpace(item)
			if item == "" || seen[item] {
				continue
			}
			seen[item] = true
			out = append(out, item)
		}
	}
	return out
}
