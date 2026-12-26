package wiki

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiffSnapshotsAndRegressions(t *testing.T) {
	baseDir := t.TempDir()
	headDir := t.TempDir()

	mustWrite(t, filepath.Join(baseDir, "index.md"), "---\nokf_version: \"0.3\"\ntitle: Home\n---\n# Home\n\n[Keep](guide.md)\n")
	mustWrite(t, filepath.Join(baseDir, "guide.md"), `---
type: Guide
title: Guide
generated: { by: "human:a", at: "2026-01-01T00:00:00Z" }
verified:
  - { by: "human:a", at: "2026-01-02T00:00:00Z" }
---
# Guide
`)

	mustWrite(t, filepath.Join(headDir, "index.md"), "---\nokf_version: \"0.3\"\ntitle: Home\n---\n# Home\n\n[Dead](gone.md)\n")
	mustWrite(t, filepath.Join(headDir, "guide.md"), `---
type: Guide
title: Guide
generated: { by: "agent/1.0", at: "2026-02-01T00:00:00Z" }
verified:
  - { by: "human:a", at: "2026-01-02T00:00:00Z" }
---
# Guide
`)
	mustWrite(t, filepath.Join(headDir, "extra.md"), `---
type: Guide
title: Extra
---
# Extra
`)

	cfg := Config{Brand: Brand{Name: "t"}}
	baseSnap, err := LoadDiffSnapshot(baseDir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	headSnap, err := LoadDiffSnapshot(headDir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	diff := DiffSnapshots(baseSnap, headSnap)

	if diff.Summary.PagesAdded != 1 || diff.Summary.PagesChanged != 2 {
		t.Errorf("page summary = %+v, want 1 added, 2 changed", diff.Summary)
	}
	if diff.Summary.TrustRegressions != 1 || diff.TrustRegressions[0].ID != "page:guide" {
		t.Errorf("trust regressions = %+v, want page:guide", diff.TrustRegressions)
	}
	if diff.Summary.NewBrokenLinks != 1 || diff.Graph.NewBrokenLinks[0].To != "page:gone" {
		t.Errorf("new broken links = %+v, want page:gone", diff.Graph.NewBrokenLinks)
	}
	if diff.Summary.NewOrphans < 1 {
		t.Errorf("expected at least one new orphan (guide or extra), got %+v", diff.Graph.NewOrphans)
	}
	if !diff.HasRegressions() {
		t.Error("HasRegressions() = false, want true")
	}
	md := diff.FormatMarkdown()
	if !strings.Contains(md, "Trust regressions") || strings.Contains(md, "\u2014") {
		t.Errorf("unexpected markdown output: %s", md)
	}
}

func TestDiffGitBase(t *testing.T) {
	repo := t.TempDir()
	docs := filepath.Join(repo, "docs")
	mustMkdir(t, docs)
	git := func(args ...string) {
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
	git("init")
	mustWrite(t, filepath.Join(docs, "index.md"), "---\nokf_version: \"0.3\"\ntitle: Home\n---\n# Home\n")
	git("add", ".")
	git("commit", "-m", "init")

	mustWrite(t, filepath.Join(docs, "added.md"), "---\ntype: Guide\ntitle: Added\n---\n# Added\n")
	diff, err := DiffGitBase(docs, repo, "HEAD", Config{Brand: Brand{Name: "t"}})
	if err != nil {
		t.Fatal(err)
	}
	if diff.Summary.PagesAdded != 1 {
		t.Errorf("git diff summary = %+v, want 1 added page", diff.Summary)
	}
	if _, err := DiffGitBase(docs, repo, "--output=/tmp/evil", Config{Brand: Brand{Name: "t"}}); err == nil {
		t.Error("expected flag-like git ref to be rejected")
	}
}
