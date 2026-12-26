package wiki

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDigestAttentionRankingAndFiles(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "index.md"), `---
okf_version: "0.3"
title: Home
---
# Home

[Hub](hub.md)
[A](a.md)
[B](b.md)
[Leaf](leaf.md)
`)
	mustWrite(t, filepath.Join(dir, "hub.md"), `---
type: Guide
title: Central hub
stale_after: 2020-01-01
---
# Central hub
`)
	mustWrite(t, filepath.Join(dir, "a.md"), "---\ntype: Guide\ntitle: A\n---\n# A\n[Hub](hub.md)\n")
	mustWrite(t, filepath.Join(dir, "b.md"), "---\ntype: Guide\ntitle: B\n---\n# B\n[Hub](hub.md)\n")
	mustWrite(t, filepath.Join(dir, "leaf.md"), `---
type: Guide
title: Leaf
status: draft
---
# Leaf
`)
	mustWrite(t, filepath.Join(dir, "verified.md"), `---
type: Guide
title: Verified page
generated: { by: "human:a", at: "2026-01-01T00:00:00Z" }
verified:
  - { by: "human:a", at: "2026-01-02T00:00:00Z" }
---
# Verified page
`)
	mustMkdir(t, filepath.Join(dir, "logs", "2026-12"))
	mustWrite(t, filepath.Join(dir, "logs", "2026-12", "index.md"), "# December\n")
	mustWrite(t, filepath.Join(dir, "logs", "2026-12", "20-change.md"), `---
type: Log Entry
title: Recent change
description: Updated something.
tags: [log]
---
# Recent change
`)

	r, err := New(Config{Content: dir, Base: "/wiki/", Brand: Brand{Name: "t"}})
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if err := r.RenderAll(out); err != nil {
		t.Fatal(err)
	}
	site := filepath.Join(out, "wiki")
	d, err := LoadDigest(site)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Attention) < 2 || d.Attention[0].ID != "page:hub" {
		t.Fatalf("expected page:hub at top of attention queue, got %+v", d.Attention)
	}
	if d.Summary.Drafts != 1 || d.Summary.Stale != 1 || d.Summary.HumanReviewed != 1 || d.Summary.RecentChanges != 1 {
		t.Errorf("unexpected digest summary: %+v", d.Summary)
	}
	if _, err := os.Stat(filepath.Join(site, "digest.html")); err != nil {
		t.Fatalf("digest.html missing: %v", err)
	}
	html, err := os.ReadFile(filepath.Join(site, "digest.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(html), "Central hub") || !strings.Contains(string(html), "digest.json") {
		t.Errorf("digest.html missing expected content")
	}

	// Graph catalogue should carry trust and stale fields on page nodes.
	g, err := LoadGraphCorpus(site)
	if err != nil {
		t.Fatal(err)
	}
	var sawVerified, sawStale bool
	for _, n := range g.Graph.Nodes {
		if n.ID == "page:verified" && n.Trust == trustHuman {
			sawVerified = true
		}
		if n.ID == "page:hub" && n.Stale {
			sawStale = true
		}
	}
	if !sawVerified || !sawStale {
		t.Errorf("graph trust/stale fields missing (verified=%v stale=%v)", sawVerified, sawStale)
	}
}

func TestTreeDigestAggregation(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"alpha", "beta"} {
		mustMkdir(t, filepath.Join(dir, name))
		mustWrite(t, filepath.Join(dir, name, "index.md"), "---\nokf_version: \"0.3\"\ntitle: "+name+"\n---\n# "+name+"\n")
		mustWrite(t, filepath.Join(dir, name, "draft.md"), "---\ntype: Decision\ntitle: "+name+" decision\nstatus: draft\n---\n# Decision\n")
	}
	out := t.TempDir()
	r, err := New(Config{Content: dir, Base: "/family/", Brand: Brand{Name: "t"}, MultiSite: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.RenderSites(out); err != nil {
		t.Fatal(err)
	}
	d, err := LoadDigest(filepath.Join(out, "family"))
	if err != nil {
		t.Fatal(err)
	}
	if d.Summary.Drafts != 2 || d.Summary.Decisions != 2 {
		t.Errorf("tree digest summary = %+v, want 2 drafts and 2 decisions", d.Summary)
	}
	if _, err := os.Stat(filepath.Join(out, "family", "digest.html")); err != nil {
		t.Fatalf("tree digest.html missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "family", "alpha", "digest.json")); err != nil {
		t.Fatalf("per-wiki digest.json missing: %v", err)
	}
}
