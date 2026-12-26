package wiki

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRulesIndexAndMatching(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "index.md"), "---\nokf_version: \"0.3\"\ntitle: Home\n---\n# Home\n")
	mustWrite(t, filepath.Join(dir, "global.md"), `---
type: Invariant
title: No sudo
tags: [safety]
---
# No sudo

Never run sudo unless explicitly requested.
`)
	mustWrite(t, filepath.Join(dir, "scoped.md"), `---
type: Rule
title: Graph schema rule
tags: [graph]
applies_to:
  - "internal/wiki/graph*.go"
  - "internal/wiki/themes/**/*.js"
---
# Graph schema rule

Keep graph.json additive in v1.
`)
	mustWrite(t, filepath.Join(dir, "old.md"), `---
type: Rule
title: Deprecated rule
status: deprecated
---
# Deprecated rule

Do not return me.
`)
	mustWrite(t, filepath.Join(dir, "draft.md"), `---
type: Guidance
title: Draft rule
status: draft
---
# Draft rule

Hidden unless requested.
`)

	r, err := New(Config{Content: dir, Base: "/wiki/", Brand: Brand{Name: "t"}})
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if err := r.RenderAll(out); err != nil {
		t.Fatal(err)
	}
	idx, err := LoadRulesIndex(filepath.Join(out, "wiki"))
	if err != nil {
		t.Fatal(err)
	}
	if len(idx.Rules) != 4 {
		t.Fatalf("rules count = %d, want 4", len(idx.Rules))
	}

	// Matching a path inside applies_to ranks scoped rule first and keeps global rule.
	resp := idx.Match(RulesQuery{Path: "internal/wiki/graph.go"})
	if resp.Total != 2 {
		t.Fatalf("matched rules = %+v, want 2 (scoped + global)", resp.Rules)
	}
	if resp.Rules[0].PageID != "page:scoped" {
		t.Errorf("top rule = %q, want page:scoped", resp.Rules[0].PageID)
	}
	if !strings.Contains(resp.Rules[0].Text, "Keep graph.json additive in v1.") {
		t.Errorf("verbatim rule text missing: %q", resp.Rules[0].Text)
	}

	// Non-matching path excludes scoped rule, deprecated, and draft.
	resp = idx.Match(RulesQuery{Path: "README.md"})
	if resp.Total != 1 || resp.Rules[0].PageID != "page:global" {
		t.Errorf("unscoped path match = %+v, want only page:global", resp.Rules)
	}

	// IncludeDraft reveals the draft rule.
	resp = idx.Match(RulesQuery{Path: "README.md", IncludeDraft: true})
	if resp.Total != 2 {
		t.Errorf("includeDraft match = %+v, want 2 rules", resp.Rules)
	}
}

func TestContextForMinTrustAndReceipts(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "index.md"), "---\nokf_version: \"0.3\"\ntitle: Home\n---\n# Home\n")
	mustWrite(t, filepath.Join(dir, "verified.md"), `---
type: Guide
title: Trusted guide
generated: { by: "human:a", at: "2026-01-01T00:00:00Z" }
verified:
  - { by: "human:a", at: "2026-01-02T00:00:00Z" }
---
# Trusted guide

Cache invalidation happens cleanly on render.
`)
	mustWrite(t, filepath.Join(dir, "stale.md"), `---
type: Guide
title: Stale guide
status: deprecated
superseded_by: verified.md
stale_after: 2020-01-01
---
# Stale guide

Cache invalidation notes that expired.
`)

	r, err := New(Config{Content: dir, Base: "/wiki/", Brand: Brand{Name: "t"}})
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if err := r.RenderAll(out); err != nil {
		t.Fatal(err)
	}
	corpus, err := LoadSearchCorpus(filepath.Join(out, "wiki"), "/wiki/")
	if err != nil {
		t.Fatal(err)
	}

	// Without minTrust, both return and stale page carries warnings + receipt.
	resp, err := corpus.ContextFor("cache invalidation", SearchOptions{Limit: 5}, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Receipt == nil || resp.Receipt.SectionsReturned != 2 || resp.Receipt.BudgetTokens != 1000 {
		t.Fatalf("unexpected receipt: %+v", resp.Receipt)
	}
	sawWarning := false
	for _, res := range resp.Results {
		if res.PageID == "page:stale" && res.Stale && len(res.Warnings) > 0 {
			sawWarning = true
		}
	}
	if !sawWarning {
		t.Errorf("expected stale/deprecated warnings on page:stale, got %+v", resp.Results)
	}

	// With minTrust human-reviewed, only verified.md returns.
	trusted, err := corpus.ContextFor("cache invalidation", SearchOptions{Limit: 5, MinTrust: "human-reviewed"}, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if len(trusted.Results) != 1 || trusted.Results[0].PageID != "page:verified" {
		t.Errorf("minTrust human-reviewed results = %+v, want only page:verified", trusted.Results)
	}
}
