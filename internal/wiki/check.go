package wiki

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// CheckSeverity classifies a deterministic check finding.
type CheckSeverity string

const (
	CheckError   CheckSeverity = "error"
	CheckWarning CheckSeverity = "warning"
)

// CheckProfile selects policy checks applied on top of core OKF v0.3 rules.
type CheckProfile string

const (
	ProfileDefault  CheckProfile = "default"
	ProfileDocs     CheckProfile = "docs"
	ProfileResearch CheckProfile = "research"
)

// DefaultDuplicateThreshold is the Jaccard token overlap threshold above which
// two distinct subjects are reported as near-duplicates.
const DefaultDuplicateThreshold = 0.55

// CheckFinding is one addressable validation, provenance, health, or drift finding.
type CheckFinding struct {
	Rule     string        `json:"rule"`
	Severity CheckSeverity `json:"severity"`
	Page     string        `json:"page,omitempty"`
	File     string        `json:"file,omitempty"`
	Line     int           `json:"line,omitempty"`
	Message  string        `json:"message"`
	Target   string        `json:"target,omitempty"`
	Score    float64       `json:"score,omitempty"`
}

// CheckOptions configures a check pass over a loaded Renderer.
type CheckOptions struct {
	Repo               string
	Profile            CheckProfile
	Strict             bool
	DuplicateThreshold float64
	Now                time.Time
}

// CheckReport summarizes all deterministic findings from one check pass.
type CheckReport struct {
	Version     int            `json:"version"`
	GeneratedAt string         `json:"generatedAt,omitempty"`
	Profile     CheckProfile   `json:"profile"`
	Errors      int            `json:"errors"`
	Warnings    int            `json:"warnings"`
	Findings    []CheckFinding `json:"findings"`
}

// Check runs OKF v0.3 schema, lifecycle, provenance, link/anchor, subject-aware
// duplicate, and optional code-drift checks over the loaded bundle.
func (r *Renderer) Check(opts CheckOptions) CheckReport {
	profile := opts.Profile
	if profile == "" {
		profile = ProfileDefault
	}
	now := opts.Now
	if now.IsZero() {
		if parsed, err := time.Parse("2006-01-02", r.generatedAt); err == nil {
			now = parsed.UTC()
		} else {
			now = time.Now().UTC()
		}
	}
	dupThreshold := opts.DuplicateThreshold
	if dupThreshold <= 0 {
		dupThreshold = DefaultDuplicateThreshold
	}
	repoRoot := opts.Repo
	if repoRoot == "" {
		repoRoot = r.cfg.Repo
	}
	drift := newDriftResolver(r.cfg.Content, repoRoot)

	var findings []CheckFinding
	add := func(f CheckFinding) {
		findings = append(findings, f)
	}

	for _, w := range r.FrontmatterWarnings() {
		add(CheckFinding{
			Rule:     "okf/frontmatter/invalid",
			Severity: CheckWarning,
			Page:     pageNodeID(w.Page),
			File:     w.Page + ".md",
			Message:  w.Detail,
		})
	}
	for _, w := range r.TitleWarnings() {
		msg := fmt.Sprintf("title is %d characters; keep it to %d or fewer", w.Length, TitleWarningMax)
		if w.LineBreak {
			msg = "title contains a line break"
		}
		add(CheckFinding{
			Rule:     "okf/frontmatter/title-length",
			Severity: CheckWarning,
			Page:     pageNodeID(w.Page),
			File:     w.Page + ".md",
			Message:  msg,
		})
	}

	pageBySlug := make(map[string]Page)
	var contentPages []Page
	for _, s := range r.sections {
		for _, p := range s.Pages {
			if p.Synthetic {
				continue
			}
			pageBySlug[p.Slug] = p
			contentPages = append(contentPages, p)
		}
	}

	for _, p := range contentPages {
		pageID := pageNodeID(p.Slug)
		file := p.Slug + ".md"

		if status := strings.TrimSpace(p.Status); status != "" {
			switch status {
			case "draft", "stable", "deprecated":
			default:
				add(CheckFinding{
					Rule:     "okf/lifecycle/status-invalid",
					Severity: CheckError,
					Page:     pageID,
					File:     file,
					Message:  fmt.Sprintf("status must be draft, stable, or deprecated, got %q", status),
				})
			}
		}

		switch staleStatus(p.StaleAfter, now) {
		case staleMalformed:
			add(CheckFinding{
				Rule:     "okf/lifecycle/stale-after-invalid",
				Severity: CheckError,
				Page:     pageID,
				File:     file,
				Message:  fmt.Sprintf("stale_after is not a valid RFC 3339 date or date-time: %q", p.StaleAfter),
			})
		case staleExpired:
			add(CheckFinding{
				Rule:     "okf/lifecycle/stale",
				Severity: CheckWarning,
				Page:     pageID,
				File:     file,
				Message:  fmt.Sprintf("page is stale past stale_after %s", p.StaleAfter),
			})
		}

		for _, v := range p.Verified {
			if !strings.Contains(v.By, ":") && !strings.Contains(v.By, "/") {
				add(CheckFinding{
					Rule:     "okf/trust/actor-convention",
					Severity: CheckWarning,
					Page:     pageID,
					File:     file,
					Target:   v.By,
					Message:  fmt.Sprintf("verified actor %q lacks a scheme prefix (human:, process:, team:) or agent/version", v.By),
				})
			}
		}
		if len(p.Verified) > 0 && p.TrustTier == trustUnverified {
			if _, ok := parseOKFTime(p.GeneratedAt); ok {
				add(CheckFinding{
					Rule:     "okf/trust/verified-stale",
					Severity: CheckWarning,
					Page:     pageID,
					File:     file,
					Message:  "verified events predate generated.at, so trust tier is unverified",
				})
			}
		}

		if strings.EqualFold(strings.TrimSpace(p.Type), "Attested Computation") && !p.Contract.Attestable() {
			add(CheckFinding{
				Rule:     "okf/computation/not-attestable",
				Severity: CheckWarning,
				Page:     pageID,
				File:     file,
				Message:  "Attested Computation is missing runtime or attester.resource",
			})
		}

		for _, dupID := range p.sourceDuplicateIDs {
			add(CheckFinding{
				Rule:     "okf/sources/id-duplicate",
				Severity: CheckWarning,
				Page:     pageID,
				File:     file,
				Target:   dupID,
				Message:  fmt.Sprintf("duplicate sources id %q", dupID),
			})
		}
		for _, label := range p.footnoteUnmatched {
			add(CheckFinding{
				Rule:     "okf/sources/footnote-unmatched",
				Severity: CheckWarning,
				Page:     pageID,
				File:     file,
				Target:   label,
				Message:  fmt.Sprintf("footnote %q does not match any sources[].id", label),
			})
		}
		if requiresSources(p.Type, profile) && len(p.Sources) == 0 && !isIndexPage(pageID) && !isLogEntry(p) {
			add(CheckFinding{
				Rule:     "okf/sources/missing-on-typed",
				Severity: CheckWarning,
				Page:     pageID,
				File:     file,
				Message:  fmt.Sprintf("page of type %q declares no sources", p.Type),
			})
		}

		for _, l := range p.links {
			if l.BrokenCross != "" {
				add(CheckFinding{
					Rule:     "okf/links/broken",
					Severity: CheckWarning,
					Page:     pageID,
					File:     file,
					Target:   l.BrokenCross,
					Message:  fmt.Sprintf("broken cross-wiki link target %q", l.BrokenCross),
				})
				continue
			}
			if l.Cross != "" || l.To == "" {
				continue
			}
			target, ok := pageBySlug[l.To]
			if !ok {
				add(CheckFinding{
					Rule:     "okf/links/broken",
					Severity: CheckWarning,
					Page:     pageID,
					File:     file,
					Target:   pageNodeID(l.To),
					Message:  fmt.Sprintf("broken link target %q", l.To+".md"),
				})
				continue
			}
			if l.TargetAnchor != "" {
				anchor := decodePathTarget(l.TargetAnchor)
				if !target.headingIDs[anchor] {
					add(CheckFinding{
						Rule:     "okf/links/broken-anchor",
						Severity: CheckWarning,
						Page:     pageID,
						File:     file,
						Target:   pageNodeID(l.To) + "#" + anchor,
						Message:  fmt.Sprintf("heading anchor #%s not found on %s.md", anchor, l.To),
					})
				}
			}
		}
		for _, rawAnchor := range p.selfAnchors {
			anchor := decodePathTarget(rawAnchor)
			if anchor != "" && !p.headingIDs[anchor] {
				add(CheckFinding{
					Rule:     "okf/links/broken-anchor",
					Severity: CheckWarning,
					Page:     pageID,
					File:     file,
					Target:   pageID + "#" + anchor,
					Message:  fmt.Sprintf("heading anchor #%s not found on %s.md", anchor, p.Slug),
				})
			}
		}

		for _, f := range drift.checkPage(p) {
			add(f)
		}
	}

	for _, f := range checkNearDuplicates(contentPages, dupThreshold) {
		add(f)
	}

	sort.Slice(findings, func(i, j int) bool {
		if findings[i].Severity != findings[j].Severity {
			return findings[i].Severity == CheckError
		}
		if findings[i].Rule != findings[j].Rule {
			return findings[i].Rule < findings[j].Rule
		}
		if findings[i].Page != findings[j].Page {
			return findings[i].Page < findings[j].Page
		}
		if findings[i].Target != findings[j].Target {
			return findings[i].Target < findings[j].Target
		}
		return findings[i].Message < findings[j].Message
	})

	rep := CheckReport{
		Version:     agentStateVersion,
		GeneratedAt: r.generatedAt,
		Profile:     profile,
		Findings:    findings,
	}
	if rep.Findings == nil {
		rep.Findings = []CheckFinding{}
	}
	for _, f := range rep.Findings {
		if f.Severity == CheckError {
			rep.Errors++
		} else {
			rep.Warnings++
		}
	}
	return rep
}

func requiresSources(pageType string, profile CheckProfile) bool {
	t := strings.ToLower(strings.TrimSpace(pageType))
	switch profile {
	case ProfileResearch:
		return t != "" && t != "index" && t != "log entry" && t != "overview"
	default:
		return t == "decision" || t == "evaluation"
	}
}

func checkNearDuplicates(pages []Page, threshold float64) []CheckFinding {
	type subjectInfo struct {
		subject string
		pageID  string
		file    string
		title   string
		tokens  map[string]bool
	}
	bySubject := make(map[string]subjectInfo)
	for _, p := range pages {
		ap := AgentPage{ID: pageNodeID(p.Slug), Type: p.Type, Title: pageTitle(p), Description: p.Description}
		if !similarCandidatePage(ap) || isIndexPage(ap.ID) {
			continue
		}
		_, subject, role := similarPageKey(ap)
		// Only one representative page per subject (preferring overview) enters
		// comparison, so role siblings under the same directory never flag each other.
		if _, ok := bySubject[subject]; ok && role != "overview" {
			continue
		}
		raw := strings.TrimSpace(pageTitle(p) + " " + p.Description)
		toks, _ := similarTokens(raw)
		if len(toks) < 3 {
			continue
		}
		set := make(map[string]bool, len(toks))
		for _, tok := range toks {
			set[tok] = true
		}
		bySubject[subject] = subjectInfo{
			subject: subject,
			pageID:  ap.ID,
			file:    p.Slug + ".md",
			title:   pageTitle(p),
			tokens:  set,
		}
	}
	keys := make([]string, 0, len(bySubject))
	for k := range bySubject {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var out []CheckFinding
	for i := 0; i < len(keys); i++ {
		a := bySubject[keys[i]]
		for j := i + 1; j < len(keys); j++ {
			b := bySubject[keys[j]]
			sim := jaccard(a.tokens, b.tokens)
			if sim >= threshold {
				out = append(out, CheckFinding{
					Rule:     "okf/health/near-duplicate",
					Severity: CheckWarning,
					Page:     a.pageID,
					File:     a.file,
					Target:   b.pageID,
					Score:    math.Round(sim*1000) / 1000,
					Message:  fmt.Sprintf("subject closely resembles %s (%q vs %q, similarity %.2f)", b.subject, a.title, b.title, sim),
				})
			}
		}
	}
	return out
}

func jaccard(a, b map[string]bool) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	inter := 0
	for k := range a {
		if b[k] {
			inter++
		}
	}
	union := len(a) + len(b) - inter
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

func (r *Renderer) treeCheckReport() CheckReport {
	rep := CheckReport{
		Version:     agentStateVersion,
		GeneratedAt: r.generatedAt,
		Profile:     ProfileDefault,
		Findings:    append([]CheckFinding{}, r.treeFindings...),
	}
	if rep.Findings == nil {
		rep.Findings = []CheckFinding{}
	}
	for _, f := range rep.Findings {
		if f.Severity == CheckError {
			rep.Errors++
		} else {
			rep.Warnings++
		}
	}
	return rep
}

func mergeCheckIntoHealth(h *GraphHealth, rep CheckReport) {
	if len(rep.Findings) == 0 {
		return
	}
	h.Findings = append([]CheckFinding{}, rep.Findings...)
	driftedSeen := map[string]bool{}
	titleByID := map[string]string{}
	for _, n := range h.MostConnected {
		titleByID[n.ID] = n.Title
	}
	for _, o := range h.Orphans {
		titleByID[o.ID] = o.Title
	}
	for _, s := range h.Stale {
		titleByID[s.ID] = s.Title
	}
	var drifted []HealthPage
	for _, f := range rep.Findings {
		if f.Rule != "okf/drift/code-changed" && f.Rule != "okf/drift/source-missing" {
			continue
		}
		if f.Page == "" || driftedSeen[f.Page] {
			continue
		}
		driftedSeen[f.Page] = true
		title := titleByID[f.Page]
		if title == "" {
			title = strings.TrimPrefix(f.Page, "page:")
		}
		drifted = append(drifted, HealthPage{ID: f.Page, Title: title})
	}
	sort.Slice(drifted, func(i, j int) bool { return drifted[i].ID < drifted[j].ID })
	if len(drifted) > 0 {
		h.Drifted = drifted
	}
}

// FormatText renders findings as compact lines suitable for terminal output.
func (rep CheckReport) FormatText() string {
	if len(rep.Findings) == 0 {
		return fmt.Sprintf("okf-wiki check: 0 errors, 0 warnings (profile %s)\n", rep.Profile)
	}
	var b strings.Builder
	for _, f := range rep.Findings {
		sev := "WARN"
		if f.Severity == CheckError {
			sev = "ERROR"
		}
		loc := f.File
		if loc == "" {
			loc = f.Page
		}
		if f.Line > 0 {
			loc = fmt.Sprintf("%s:%d", loc, f.Line)
		}
		fmt.Fprintf(&b, "%-5s %-34s %s: %s\n", sev, f.Rule, loc, f.Message)
	}
	fmt.Fprintf(&b, "okf-wiki check: %d error(s), %d warning(s) (profile %s)\n", rep.Errors, rep.Warnings, rep.Profile)
	return b.String()
}

// SARIF encodes the report as SARIF 2.1.0 JSON for GitHub Code Scanning.
func (rep CheckReport) SARIF() ([]byte, error) {
	type sarifRule struct {
		ID               string            `json:"id"`
		ShortDescription map[string]string `json:"shortDescription"`
	}
	type sarifLoc struct {
		PhysicalLocation struct {
			ArtifactLocation struct {
				URI string `json:"uri"`
			} `json:"artifactLocation"`
			Region *struct {
				StartLine int `json:"startLine"`
			} `json:"region,omitempty"`
		} `json:"physicalLocation"`
	}
	type sarifResult struct {
		RuleID    string            `json:"ruleId"`
		Level     string            `json:"level"`
		Message   map[string]string `json:"message"`
		Locations []sarifLoc        `json:"locations,omitempty"`
	}

	ruleSeen := map[string]bool{}
	var rules []sarifRule
	results := make([]sarifResult, 0, len(rep.Findings))
	for _, f := range rep.Findings {
		if !ruleSeen[f.Rule] {
			ruleSeen[f.Rule] = true
			rules = append(rules, sarifRule{
				ID:               f.Rule,
				ShortDescription: map[string]string{"text": f.Rule},
			})
		}
		level := "warning"
		if f.Severity == CheckError {
			level = "error"
		}
		res := sarifResult{
			RuleID:  f.Rule,
			Level:   level,
			Message: map[string]string{"text": f.Message},
		}
		if f.File != "" {
			var loc sarifLoc
			loc.PhysicalLocation.ArtifactLocation.URI = f.File
			if f.Line > 0 {
				loc.PhysicalLocation.Region = &struct {
					StartLine int `json:"startLine"`
				}{StartLine: f.Line}
			}
			res.Locations = []sarifLoc{loc}
		}
		results = append(results, res)
	}
	sort.Slice(rules, func(i, j int) bool { return rules[i].ID < rules[j].ID })

	doc := map[string]any{
		"$schema": "https://json.schemastore.org/sarif-2.1.0.json",
		"version": "2.1.0",
		"runs": []map[string]any{
			{
				"tool": map[string]any{
					"driver": map[string]any{
						"name":  "okf-wiki",
						"rules": rules,
					},
				},
				"results": results,
			},
		},
	}
	return json.MarshalIndent(doc, "", "  ")
}
