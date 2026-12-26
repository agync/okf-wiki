package wiki

import (
	"archive/tar"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// DiffSnapshot captures a bundle or rendered site for comparison.
type DiffSnapshot struct {
	Ref      string
	Manifest AgentManifest
	Graph    GraphIndex
	Health   GraphHealth
}

// DiffPageChange describes one page added, changed, or removed between snapshots.
type DiffPageChange struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Kind         string `json:"kind"` // added, changed, removed
	ContentHash  string `json:"contentHash,omitempty"`
	PreviousHash string `json:"previousHash,omitempty"`
	TrustBefore  string `json:"trustBefore,omitempty"`
	TrustAfter   string `json:"trustAfter,omitempty"`
	SupersededBy string `json:"supersededBy,omitempty"`
}

// TrustRegression records a page whose OKF trust tier dropped.
type TrustRegression struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Before string `json:"before"`
	After  string `json:"after"`
}

// GraphDiff records structural topology changes between snapshots.
type GraphDiff struct {
	AddedNodes          []string     `json:"addedNodes,omitempty"`
	RemovedNodes        []string     `json:"removedNodes,omitempty"`
	AddedEdges          []GraphEdge  `json:"addedEdges,omitempty"`
	RemovedEdges        []GraphEdge  `json:"removedEdges,omitempty"`
	NewOrphans          []HealthPage `json:"newOrphans,omitempty"`
	ResolvedOrphans     []HealthPage `json:"resolvedOrphans,omitempty"`
	NewBrokenLinks      []HealthLink `json:"newBrokenLinks,omitempty"`
	ResolvedBrokenLinks []HealthLink `json:"resolvedBrokenLinks,omitempty"`
}

// HealthDelta records check findings introduced or resolved between snapshots.
type HealthDelta struct {
	NewFindings      []CheckFinding `json:"newFindings,omitempty"`
	ResolvedFindings []CheckFinding `json:"resolvedFindings,omitempty"`
}

// DiffSummary holds category counts for quick inspection and CI gates.
type DiffSummary struct {
	PagesAdded          int `json:"pagesAdded"`
	PagesChanged        int `json:"pagesChanged"`
	PagesRemoved        int `json:"pagesRemoved"`
	TrustRegressions    int `json:"trustRegressions"`
	NewOrphans          int `json:"newOrphans"`
	NewBrokenLinks      int `json:"newBrokenLinks"`
	NewHealthFindings   int `json:"newHealthFindings"`
	ResolvedFindings    int `json:"resolvedFindings"`
	AddedGraphNodes     int `json:"addedGraphNodes"`
	RemovedGraphNodes   int `json:"removedGraphNodes"`
	AddedGraphEdges     int `json:"addedGraphEdges"`
	RemovedGraphEdges   int `json:"removedGraphEdges"`
	NewHealthErrorCount int `json:"newHealthErrors"`
}

// WikiDiff is the full concept, trust, graph, and health delta between two snapshots.
type WikiDiff struct {
	Version          int               `json:"version"`
	GeneratedAt      string            `json:"generatedAt,omitempty"`
	BaseRef          string            `json:"baseRef,omitempty"`
	HeadRef          string            `json:"headRef,omitempty"`
	Summary          DiffSummary       `json:"summary"`
	Pages            []DiffPageChange  `json:"pages"`
	TrustRegressions []TrustRegression `json:"trustRegressions,omitempty"`
	Graph            GraphDiff         `json:"graph"`
	Health           HealthDelta       `json:"health"`
}

// HasRegressions reports whether the diff introduced broken links, trust
// regressions, or new error-level check findings.
func (d WikiDiff) HasRegressions() bool {
	return d.Summary.TrustRegressions > 0 || d.Summary.NewBrokenLinks > 0 || d.Summary.NewHealthErrorCount > 0
}

// LoadDiffSnapshot loads a snapshot from either a rendered output directory
// (containing pages.json, graph.json, health.json) or a raw OKF bundle directory.
func LoadDiffSnapshot(dir string, cfg Config) (DiffSnapshot, error) {
	if _, err := os.Stat(filepath.Join(dir, "pages.json")); err == nil {
		return loadRenderedSnapshot(dir)
	}
	cfg.Content = dir
	if cfg.Brand.Name == "" {
		cfg.Brand.Name = "okf-wiki"
	}
	r, err := New(cfg)
	if err != nil {
		return DiffSnapshot{}, err
	}
	return snapshotFromRenderer(dir, r), nil
}

func loadRenderedSnapshot(dir string) (DiffSnapshot, error) {
	pages, err := readAgentPages(dir)
	if err != nil {
		return DiffSnapshot{}, err
	}
	graph, err := LoadGraphCorpus(dir)
	if err != nil {
		return DiffSnapshot{}, err
	}
	health, err := LoadGraphHealth(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return DiffSnapshot{}, err
	}
	return DiffSnapshot{
		Ref:      dir,
		Manifest: AgentManifest{Version: agentVersion, Pages: pages},
		Graph:    graph.Graph,
		Health:   health,
	}, nil
}

func snapshotFromRenderer(ref string, r *Renderer) DiffSnapshot {
	pages := r.agentPagesAt(r.agentURLBase())
	graph := r.BuildGraph()
	rep := r.Check(CheckOptions{Repo: r.cfg.Repo})
	health := buildGraphHealth(graph, pages, r.generatedAt, r.crossBroken...)
	mergeCheckIntoHealth(&health, rep)
	return DiffSnapshot{
		Ref: ref,
		Manifest: AgentManifest{
			Version:     agentVersion,
			OKFVersion:  r.okfVersion,
			GeneratedAt: r.generatedAt,
			Pages:       pages,
		},
		Graph:  graph,
		Health: health,
	}
}

// DiffGitBase compares the bundle at baseRef in repoRoot against the working
// tree bundle at bundleDir using git archive so the working tree stays untouched.
func DiffGitBase(bundleDir, repoRoot, baseRef string, cfg Config) (WikiDiff, error) {
	absRepo, err := filepath.Abs(repoRoot)
	if err != nil {
		return WikiDiff{}, err
	}
	absBundle, err := filepath.Abs(bundleDir)
	if err != nil {
		return WikiDiff{}, err
	}
	relBundle, err := filepath.Rel(absRepo, absBundle)
	if err != nil || relBundle == ".." || strings.HasPrefix(relBundle, ".."+string(filepath.Separator)) {
		return WikiDiff{}, fmt.Errorf("bundle %s is outside repository %s", bundleDir, repoRoot)
	}
	relSlash := filepath.ToSlash(relBundle)
	if relSlash == "" {
		relSlash = "."
	}

	tmp, err := os.MkdirTemp("", "okf-wiki-diff-*")
	if err != nil {
		return WikiDiff{}, err
	}
	defer os.RemoveAll(tmp)

	var baseSnap DiffSnapshot
	if err := extractGitArchive(absRepo, baseRef, relSlash, tmp); err != nil {
		// When the bundle directory does not yet exist at baseRef, treat base as empty.
		if !strings.Contains(err.Error(), "pathspec") && !strings.Contains(err.Error(), "did not match") {
			return WikiDiff{}, err
		}
		baseSnap = DiffSnapshot{
			Ref:      baseRef,
			Manifest: AgentManifest{Version: agentVersion, Pages: []AgentPage{}},
			Graph:    GraphIndex{Version: graphVersion, Nodes: []GraphNode{}, Edges: []GraphEdge{}},
		}
	} else {
		baseBundleDir := filepath.Join(tmp, filepath.FromSlash(relSlash))
		if _, statErr := os.Stat(baseBundleDir); statErr != nil {
			baseSnap = DiffSnapshot{
				Ref:      baseRef,
				Manifest: AgentManifest{Version: agentVersion, Pages: []AgentPage{}},
				Graph:    GraphIndex{Version: graphVersion, Nodes: []GraphNode{}, Edges: []GraphEdge{}},
			}
		} else {
			baseCfg := cfg
			baseCfg.Content = baseBundleDir
			baseCfg.Repo = ""
			if baseCfg.Brand.Name == "" {
				baseCfg.Brand.Name = "okf-wiki"
			}
			baseRenderer, err := New(baseCfg)
			if err != nil {
				return WikiDiff{}, fmt.Errorf("load base bundle %s:%s: %w", baseRef, relSlash, err)
			}
			baseSnap = snapshotFromRenderer(baseRef, baseRenderer)
		}
	}

	headCfg := cfg
	headCfg.Content = absBundle
	// Keep base and head check scopes symmetric: base was archived without the
	// working repo context, so running code-drift only on head would report
	// pre-existing drift as new findings.
	headCfg.Repo = ""
	if headCfg.Brand.Name == "" {
		headCfg.Brand.Name = "okf-wiki"
	}
	headRenderer, err := New(headCfg)
	if err != nil {
		return WikiDiff{}, err
	}
	headSnap := snapshotFromRenderer("working-tree", headRenderer)
	return DiffSnapshots(baseSnap, headSnap), nil
}

func extractGitArchive(repoRoot, ref, relPath, dest string) error {
	ref = strings.TrimSpace(ref)
	if ref == "" || strings.HasPrefix(ref, "-") {
		return fmt.Errorf("invalid git ref %q", ref)
	}
	revCmd := exec.Command("git", "-C", repoRoot, "rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
	var revErr bytes.Buffer
	revCmd.Stderr = &revErr
	oidBytes, err := revCmd.Output()
	if err != nil {
		return fmt.Errorf("resolve git ref %q: %s", ref, strings.TrimSpace(revErr.String()))
	}
	oid := strings.TrimSpace(string(oidBytes))
	args := []string{"-C", repoRoot, "archive", "--format=tar", oid}
	if relPath != "." {
		args = append(args, "--", relPath)
	}
	cmd := exec.Command("git", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	tr := tar.NewReader(stdout)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			_ = cmd.Wait()
			return fmt.Errorf("git archive %s: %s: %w", ref, strings.TrimSpace(stderr.String()), err)
		}
		clean := filepath.Clean(filepath.FromSlash(hdr.Name))
		if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
			continue
		}
		target := filepath.Join(dest, clean)
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg, tar.TypeRegA:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			f, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
			if err != nil {
				return err
			}
			if _, err := io.Copy(f, tr); err != nil {
				f.Close()
				return err
			}
			if err := f.Close(); err != nil {
				return err
			}
		}
	}
	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("git archive %s: %s", ref, strings.TrimSpace(stderr.String()))
	}
	return nil
}

func trustRank(tier string) int {
	switch tier {
	case trustHuman:
		return 2
	case trustMachine:
		return 1
	default:
		return 0
	}
}

// DiffSnapshots compares two bundle/render snapshots and produces a structured
// concept, trust, graph, and health delta.
func DiffSnapshots(base, head DiffSnapshot) WikiDiff {
	out := WikiDiff{
		Version:     agentStateVersion,
		GeneratedAt: head.Manifest.GeneratedAt,
		BaseRef:     base.Ref,
		HeadRef:     head.Ref,
		Pages:       []DiffPageChange{},
	}

	basePages := make(map[string]AgentPage, len(base.Manifest.Pages))
	for _, p := range base.Manifest.Pages {
		basePages[p.ID] = p
	}
	headPages := make(map[string]AgentPage, len(head.Manifest.Pages))
	for _, p := range head.Manifest.Pages {
		headPages[p.ID] = p
		old, ok := basePages[p.ID]
		if !ok {
			out.Pages = append(out.Pages, DiffPageChange{
				ID:           p.ID,
				Title:        p.Title,
				Kind:         "added",
				ContentHash:  p.ContentHash,
				TrustAfter:   p.Trust,
				SupersededBy: p.SupersededBy,
			})
			out.Summary.PagesAdded++
			continue
		}
		if old.ContentHash != p.ContentHash || old.Trust != p.Trust || old.SupersededBy != p.SupersededBy {
			out.Pages = append(out.Pages, DiffPageChange{
				ID:           p.ID,
				Title:        p.Title,
				Kind:         "changed",
				ContentHash:  p.ContentHash,
				PreviousHash: old.ContentHash,
				TrustBefore:  old.Trust,
				TrustAfter:   p.Trust,
				SupersededBy: p.SupersededBy,
			})
			out.Summary.PagesChanged++
		}
		if trustRank(p.Trust) < trustRank(old.Trust) {
			before := old.Trust
			if before == "" {
				before = trustUnverified
			}
			after := p.Trust
			if after == "" {
				after = trustUnverified
			}
			out.TrustRegressions = append(out.TrustRegressions, TrustRegression{
				ID:     p.ID,
				Title:  p.Title,
				Before: before,
				After:  after,
			})
		}
	}
	for _, p := range base.Manifest.Pages {
		if _, ok := headPages[p.ID]; !ok {
			out.Pages = append(out.Pages, DiffPageChange{
				ID:           p.ID,
				Title:        p.Title,
				Kind:         "removed",
				PreviousHash: p.ContentHash,
				TrustBefore:  p.Trust,
			})
			out.Summary.PagesRemoved++
		}
	}
	sort.Slice(out.Pages, func(i, j int) bool {
		if out.Pages[i].Kind != out.Pages[j].Kind {
			return out.Pages[i].Kind < out.Pages[j].Kind
		}
		return out.Pages[i].ID < out.Pages[j].ID
	})
	sort.Slice(out.TrustRegressions, func(i, j int) bool { return out.TrustRegressions[i].ID < out.TrustRegressions[j].ID })
	out.Summary.TrustRegressions = len(out.TrustRegressions)

	baseNodes := make(map[string]bool, len(base.Graph.Nodes))
	for _, n := range base.Graph.Nodes {
		baseNodes[n.ID] = true
	}
	headNodes := make(map[string]bool, len(head.Graph.Nodes))
	for _, n := range head.Graph.Nodes {
		headNodes[n.ID] = true
		if !baseNodes[n.ID] {
			out.Graph.AddedNodes = append(out.Graph.AddedNodes, n.ID)
		}
	}
	for id := range baseNodes {
		if !headNodes[id] {
			out.Graph.RemovedNodes = append(out.Graph.RemovedNodes, id)
		}
	}
	sort.Strings(out.Graph.AddedNodes)
	sort.Strings(out.Graph.RemovedNodes)
	out.Summary.AddedGraphNodes = len(out.Graph.AddedNodes)
	out.Summary.RemovedGraphNodes = len(out.Graph.RemovedNodes)

	edgeKey := func(e GraphEdge) string {
		return e.Kind + "\x00" + e.From + "\x00" + e.To + "\x00" + e.Field
	}
	sortEdges := func(edges []GraphEdge) {
		sort.Slice(edges, func(i, j int) bool { return edgeKey(edges[i]) < edgeKey(edges[j]) })
	}
	baseEdges := make(map[string]GraphEdge, len(base.Graph.Edges))
	for _, e := range base.Graph.Edges {
		baseEdges[edgeKey(e)] = e
	}
	headEdges := make(map[string]GraphEdge, len(head.Graph.Edges))
	for _, e := range head.Graph.Edges {
		k := edgeKey(e)
		headEdges[k] = e
		if _, ok := baseEdges[k]; !ok {
			out.Graph.AddedEdges = append(out.Graph.AddedEdges, e)
		}
	}
	for k, e := range baseEdges {
		if _, ok := headEdges[k]; !ok {
			out.Graph.RemovedEdges = append(out.Graph.RemovedEdges, e)
		}
	}
	sortEdges(out.Graph.AddedEdges)
	sortEdges(out.Graph.RemovedEdges)
	out.Summary.AddedGraphEdges = len(out.Graph.AddedEdges)
	out.Summary.RemovedGraphEdges = len(out.Graph.RemovedEdges)

	baseOrphans := make(map[string]HealthPage, len(base.Health.Orphans))
	for _, o := range base.Health.Orphans {
		baseOrphans[o.ID] = o
	}
	headOrphans := make(map[string]HealthPage, len(head.Health.Orphans))
	for _, o := range head.Health.Orphans {
		headOrphans[o.ID] = o
		if _, ok := baseOrphans[o.ID]; !ok {
			out.Graph.NewOrphans = append(out.Graph.NewOrphans, o)
		}
	}
	for id, o := range baseOrphans {
		if _, ok := headOrphans[id]; !ok {
			out.Graph.ResolvedOrphans = append(out.Graph.ResolvedOrphans, o)
		}
	}
	sort.Slice(out.Graph.NewOrphans, func(i, j int) bool { return out.Graph.NewOrphans[i].ID < out.Graph.NewOrphans[j].ID })
	sort.Slice(out.Graph.ResolvedOrphans, func(i, j int) bool { return out.Graph.ResolvedOrphans[i].ID < out.Graph.ResolvedOrphans[j].ID })
	out.Summary.NewOrphans = len(out.Graph.NewOrphans)

	linkKey := func(l HealthLink) string { return l.From + "\x00" + l.To }
	sortLinks := func(links []HealthLink) {
		sort.Slice(links, func(i, j int) bool { return linkKey(links[i]) < linkKey(links[j]) })
	}
	baseBroken := make(map[string]HealthLink, len(base.Health.BrokenLinks))
	for _, l := range base.Health.BrokenLinks {
		baseBroken[linkKey(l)] = l
	}
	headBroken := make(map[string]HealthLink, len(head.Health.BrokenLinks))
	for _, l := range head.Health.BrokenLinks {
		k := linkKey(l)
		headBroken[k] = l
		if _, ok := baseBroken[k]; !ok {
			out.Graph.NewBrokenLinks = append(out.Graph.NewBrokenLinks, l)
		}
	}
	for k, l := range baseBroken {
		if _, ok := headBroken[k]; !ok {
			out.Graph.ResolvedBrokenLinks = append(out.Graph.ResolvedBrokenLinks, l)
		}
	}
	sortLinks(out.Graph.NewBrokenLinks)
	sortLinks(out.Graph.ResolvedBrokenLinks)
	out.Summary.NewBrokenLinks = len(out.Graph.NewBrokenLinks)

	findingKey := func(f CheckFinding) string {
		return f.Rule + "\x00" + f.Page + "\x00" + f.Target + "\x00" + f.Message
	}
	sortFindings := func(fs []CheckFinding) {
		sort.Slice(fs, func(i, j int) bool { return findingKey(fs[i]) < findingKey(fs[j]) })
	}
	baseFindings := make(map[string]CheckFinding, len(base.Health.Findings))
	for _, f := range base.Health.Findings {
		baseFindings[findingKey(f)] = f
	}
	headFindings := make(map[string]CheckFinding, len(head.Health.Findings))
	for _, f := range head.Health.Findings {
		k := findingKey(f)
		headFindings[k] = f
		if _, ok := baseFindings[k]; !ok {
			out.Health.NewFindings = append(out.Health.NewFindings, f)
			if f.Severity == CheckError {
				out.Summary.NewHealthErrorCount++
			}
		}
	}
	for k, f := range baseFindings {
		if _, ok := headFindings[k]; !ok {
			out.Health.ResolvedFindings = append(out.Health.ResolvedFindings, f)
		}
	}
	sortFindings(out.Health.NewFindings)
	sortFindings(out.Health.ResolvedFindings)
	out.Summary.NewHealthFindings = len(out.Health.NewFindings)
	out.Summary.ResolvedFindings = len(out.Health.ResolvedFindings)
	return out
}

// FormatText returns a compact terminal summary of the diff.
func (d WikiDiff) FormatText() string {
	var b strings.Builder
	s := d.Summary
	fmt.Fprintf(&b, "okf-wiki diff (%s -> %s)\n", d.BaseRef, d.HeadRef)
	fmt.Fprintf(&b, "  pages: %d added, %d changed, %d removed\n", s.PagesAdded, s.PagesChanged, s.PagesRemoved)
	fmt.Fprintf(&b, "  graph: +%d/-%d nodes, +%d/-%d edges\n", s.AddedGraphNodes, s.RemovedGraphNodes, s.AddedGraphEdges, s.RemovedGraphEdges)
	fmt.Fprintf(&b, "  risk:  %d trust regression(s), %d new orphan(s), %d new broken link(s), %d new finding(s)\n",
		s.TrustRegressions, s.NewOrphans, s.NewBrokenLinks, s.NewHealthFindings)
	for _, r := range d.TrustRegressions {
		fmt.Fprintf(&b, "  TRUST  %s: %s -> %s\n", r.ID, r.Before, r.After)
	}
	for _, l := range d.Graph.NewBrokenLinks {
		fmt.Fprintf(&b, "  BROKEN %s -> %s\n", l.From, l.To)
	}
	for _, f := range d.Health.NewFindings {
		fmt.Fprintf(&b, "  FIND   %s %s: %s\n", f.Rule, f.Page, f.Message)
	}
	return b.String()
}

func mdEscape(s string) string {
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "`", "'")
	return s
}

// FormatMarkdown renders the diff as GitHub-flavored Markdown for PR summaries.
func (d WikiDiff) FormatMarkdown() string {
	var b strings.Builder
	s := d.Summary
	b.WriteString("### OKF wiki diff\n\n")
	if d.BaseRef != "" || d.HeadRef != "" {
		fmt.Fprintf(&b, "Comparing `%s` to `%s`.\n\n", mdEscape(d.BaseRef), mdEscape(d.HeadRef))
	}
	b.WriteString("| Measure | Delta |\n| :--- | ---: |\n")
	fmt.Fprintf(&b, "| Pages added / changed / removed | +%d / ~%d / -%d |\n", s.PagesAdded, s.PagesChanged, s.PagesRemoved)
	fmt.Fprintf(&b, "| Graph nodes added / removed | +%d / -%d |\n", s.AddedGraphNodes, s.RemovedGraphNodes)
	fmt.Fprintf(&b, "| Graph edges added / removed | +%d / -%d |\n", s.AddedGraphEdges, s.RemovedGraphEdges)
	fmt.Fprintf(&b, "| Trust regressions | %d |\n", s.TrustRegressions)
	fmt.Fprintf(&b, "| New orphans | %d |\n", s.NewOrphans)
	fmt.Fprintf(&b, "| New broken links | %d |\n", s.NewBrokenLinks)
	fmt.Fprintf(&b, "| Check findings new / resolved | +%d / -%d |\n", s.NewHealthFindings, s.ResolvedFindings)

	if len(d.TrustRegressions) > 0 {
		b.WriteString("\n**Trust regressions**\n\n")
		for _, r := range d.TrustRegressions {
			fmt.Fprintf(&b, "- `%s` (%s): `%s` -> `%s`\n", mdEscape(r.ID), mdEscape(r.Title), mdEscape(r.Before), mdEscape(r.After))
		}
	}
	if len(d.Graph.NewBrokenLinks) > 0 {
		b.WriteString("\n**New broken links**\n\n")
		for _, l := range d.Graph.NewBrokenLinks {
			fmt.Fprintf(&b, "- `%s` -> `%s`\n", mdEscape(l.From), mdEscape(l.To))
		}
	}
	if len(d.Graph.NewOrphans) > 0 {
		b.WriteString("\n**New orphans**\n\n")
		for _, o := range d.Graph.NewOrphans {
			fmt.Fprintf(&b, "- `%s` (%s)\n", mdEscape(o.ID), mdEscape(o.Title))
		}
	}
	if len(d.Health.NewFindings) > 0 {
		b.WriteString("\n**New check findings**\n\n")
		for _, f := range d.Health.NewFindings {
			fmt.Fprintf(&b, "- `%s` (`%s`) on `%s`: %s\n", mdEscape(f.Rule), mdEscape(string(f.Severity)), mdEscape(f.Page), mdEscape(f.Message))
		}
	}
	return b.String()
}
