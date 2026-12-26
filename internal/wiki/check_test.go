package wiki

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestCheckRulesAndSARIF(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "index.md"), "---\nokf_version: \"0.3\"\ntitle: Test\n---\n# Test\n")
	mustWrite(t, filepath.Join(dir, "bad.md"), `---
type: Decision
title: Bad page
status: active
stale_after: not-a-date
generated: { by: "agent/1.0", at: "2026-10-10T00:00:00Z" }
verified:
  - { by: "alice", at: "2026-10-01T00:00:00Z" }
sources:
  - id: s1
    resource: https://example.com/a
  - id: s1
    resource: https://example.com/b
---
# Bad page

Claim one.[^s1] Claim two.[^missing]

[Broken link](nope.md)
[Bad anchor](target.md#does-not-exist)
`)
	mustWrite(t, filepath.Join(dir, "target.md"), `---
type: Guide
title: Target page
---
# Target page

## Real heading

Body.
`)
	mustWrite(t, filepath.Join(dir, "decision-nosrc.md"), `---
type: Decision
title: Decision without sources
---
# Decision without sources

Chose option A.
`)
	mustWrite(t, filepath.Join(dir, "compute.md"), `---
type: Attested Computation
title: Revenue metric
---
# Revenue metric
`)
	mustWrite(t, filepath.Join(dir, "expired.md"), `---
type: Guide
title: Expired page
stale_after: 2020-01-01
---
# Expired page
`)

	r, err := New(Config{Content: dir, Base: "/wiki/", Brand: Brand{Name: "t"}})
	if err != nil {
		t.Fatal(err)
	}
	rep := r.Check(CheckOptions{Profile: ProfileDefault, Now: time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)})

	wantRules := []string{
		"okf/lifecycle/status-invalid",
		"okf/lifecycle/stale-after-invalid",
		"okf/lifecycle/stale",
		"okf/trust/actor-convention",
		"okf/trust/verified-stale",
		"okf/computation/not-attestable",
		"okf/sources/id-duplicate",
		"okf/sources/footnote-unmatched",
		"okf/sources/missing-on-typed",
		"okf/links/broken",
		"okf/links/broken-anchor",
	}
	got := map[string]bool{}
	for _, f := range rep.Findings {
		got[f.Rule] = true
	}
	for _, rule := range wantRules {
		if !got[rule] {
			t.Errorf("missing expected rule %s in findings: %+v", rule, rep.Findings)
		}
	}
	if rep.Errors != 2 {
		t.Errorf("errors = %d, want 2 (status-invalid, stale-after-invalid)", rep.Errors)
	}

	sarifBytes, err := rep.SARIF()
	if err != nil {
		t.Fatal(err)
	}
	var sarif struct {
		Version string `json:"version"`
		Runs    []struct {
			Results []struct {
				RuleID string `json:"ruleId"`
				Level  string `json:"level"`
			} `json:"results"`
		} `json:"runs"`
	}
	if err := json.Unmarshal(sarifBytes, &sarif); err != nil {
		t.Fatalf("invalid SARIF JSON: %v", err)
	}
	if sarif.Version != "2.1.0" || len(sarif.Runs) != 1 || len(sarif.Runs[0].Results) != len(rep.Findings) {
		t.Errorf("unexpected SARIF output: %+v", sarif)
	}
}

func TestCheckNearDuplicateSkipsRoleSiblings(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "index.md"), "---\nokf_version: \"0.3\"\ntitle: Home\n---\n# Home\n")
	// Same subject role siblings must NOT be flagged.
	mustMkdir(t, filepath.Join(dir, "memory", "cognee"))
	mustWrite(t, filepath.Join(dir, "memory", "cognee", "overview.md"), `---
type: Overview
title: Cognee memory engine graph retrieval
description: Assessment of Cognee memory engine graph retrieval.
---
# Overview
`)
	mustWrite(t, filepath.Join(dir, "memory", "cognee", "report.md"), `---
type: Report
title: Cognee memory engine graph retrieval
description: Assessment of Cognee memory engine graph retrieval.
---
# Report
`)
	// Distinct subject with near-identical title/description MUST be flagged.
	mustMkdir(t, filepath.Join(dir, "search", "cognee-copy"))
	mustWrite(t, filepath.Join(dir, "search", "cognee-copy", "overview.md"), `---
type: Overview
title: Cognee memory engine graph retrieval
description: Assessment of Cognee memory engine graph retrieval.
---
# Overview
`)

	r, err := New(Config{Content: dir, Base: "/wiki/", Brand: Brand{Name: "t"}})
	if err != nil {
		t.Fatal(err)
	}
	rep := r.Check(CheckOptions{Profile: ProfileDefault})
	var dups []CheckFinding
	for _, f := range rep.Findings {
		if f.Rule == "okf/health/near-duplicate" {
			dups = append(dups, f)
		}
	}
	if len(dups) != 1 {
		t.Fatalf("near-duplicate findings = %d (%+v), want exactly 1 cross-subject match", len(dups), dups)
	}
}

func TestCheckCodeDriftWithGit(t *testing.T) {
	repo := t.TempDir()
	docs := filepath.Join(repo, "docs")
	pkg := filepath.Join(repo, "pkg")
	mustMkdir(t, docs)
	mustMkdir(t, pkg)

	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=test",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=test",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, out)
		}
	}

	runGit("init")
	mustWrite(t, filepath.Join(pkg, "engine.go"), "package pkg\n")
	mustWrite(t, filepath.Join(pkg, "stable.go"), "package pkg\n")
	mustWrite(t, filepath.Join(docs, "index.md"), "---\nokf_version: \"0.3\"\ntitle: Home\n---\n# Home\n")
	mustWrite(t, filepath.Join(docs, "engine.md"), `---
type: Design
title: Engine design
verified:
  - { by: "human:tester", at: "2025-01-01T00:00:00Z" }
sources:
  - id: eng
    resource: ../pkg/engine.go
  - id: miss
    resource: ../pkg/missing.go
x-watches:
  - "pkg/stable.go"
---
# Engine design
`)
	runGit("add", ".")
	cmd := exec.Command("git", "commit", "-m", "init")
	cmd.Dir = repo
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=test",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=test",
		"GIT_COMMITTER_EMAIL=test@example.com",
		"GIT_COMMITTER_DATE=2026-06-01T00:00:00Z",
		"GIT_AUTHOR_DATE=2026-06-01T00:00:00Z",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git commit failed: %v\n%s", err, out)
	}

	r, err := New(Config{Content: docs, Repo: repo, Base: "/wiki/", Brand: Brand{Name: "t"}})
	if err != nil {
		t.Fatal(err)
	}
	rep := r.Check(CheckOptions{Repo: repo, Profile: ProfileDefault})
	var sawChanged, sawMissing, sawWatched bool
	for _, f := range rep.Findings {
		if f.Rule == "okf/drift/code-changed" && f.Target == "pkg/engine.go" {
			sawChanged = true
		}
		if f.Rule == "okf/drift/code-changed" && f.Target == "pkg/stable.go" {
			sawWatched = true
		}
		if f.Rule == "okf/drift/source-missing" && f.Target == "pkg/missing.go" {
			sawMissing = true
		}
	}
	if !sawChanged || !sawWatched || !sawMissing {
		t.Errorf("drift findings incomplete (changed=%v watched=%v missing=%v): %+v", sawChanged, sawWatched, sawMissing, rep.Findings)
	}

	// Render should merge findings and drifted pages into health.json.
	out := t.TempDir()
	if err := r.RenderAll(out); err != nil {
		t.Fatal(err)
	}
	health, err := LoadGraphHealth(filepath.Join(out, "wiki"))
	if err != nil {
		t.Fatal(err)
	}
	if len(health.Findings) == 0 || !hasHealthPage(health.Drifted, "page:engine") {
		t.Errorf("health.json missing findings/drifted: findings=%d drifted=%+v", len(health.Findings), health.Drifted)
	}
}

func TestCheckReviewRegressions(t *testing.T) {
	// Multi-backtick span wrapping a footnote-like literal must not trigger unmatched footnote.
	if got := findFootnoteRefsInBody([]byte("Example: `` `[^fake]` ``\n````\n[^in-fence]\n```\n[^still-in-fence]\n````\nReal [^real]\n")); len(got) != 1 || got[0] != "real" {
		t.Errorf("findFootnoteRefsInBody = %v, want [real]", got)
	}
	// Multiple ** segments must complete instantaneously without exponential backtracking.
	if matchDoublestar("**/**/**/**/**/**/**/missing.go", "a/b/c/d/e/f/g/h/i/j/k/l.go") {
		t.Error("expected mismatch")
	}
	// Same-page broken anchor and target with no headings must both be flagged.
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "index.md"), "---\nokf_version: \"0.3\"\ntitle: Home\n---\n# Home\n\n[Self](#nope)\n[Empty](empty.md#missing)\n")
	mustWrite(t, filepath.Join(dir, "empty.md"), "---\ntype: Guide\ntitle: Empty\n---\nPlain text only.\n")
	r, err := New(Config{Content: dir, Base: "/wiki/", Brand: Brand{Name: "t"}})
	if err != nil {
		t.Fatal(err)
	}
	rep := r.Check(CheckOptions{Profile: ProfileDefault})
	anchors := map[string]bool{}
	for _, f := range rep.Findings {
		if f.Rule == "okf/links/broken-anchor" {
			anchors[f.Target] = true
		}
	}
	if !anchors["page:index#nope"] || !anchors["page:empty#missing"] {
		t.Errorf("expected both broken anchors, got %+v", rep.Findings)
	}
}
