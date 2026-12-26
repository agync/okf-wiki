package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/agync/okf-wiki/internal/wiki"
)

func runDiff(args []string) {
	fs := flag.NewFlagSet("diff", flag.ExitOnError)
	baseDir := fs.String("base-dir", "", "base bundle or rendered directory")
	headDir := fs.String("head-dir", "", "head bundle or rendered directory")
	gitBase := fs.String("git-base", "", "Git ref to compare the current bundle against")
	content := fs.String("content", env("OKF_WIKI_CONTENT", ""), "OKF bundle directory (with --git-base)")
	repo := fs.String("repo", env("OKF_WIKI_REPO", "."), "repository root (with --git-base)")
	asJSON := fs.Bool("json", false, "write JSON diff")
	asMarkdown := fs.Bool("markdown", false, "write GitHub-flavored Markdown summary")
	failOnReg := fs.Bool("fail-on-regression", false, "exit 1 on trust regressions, new broken links, or new errors")
	fs.Parse(reorderArgs(args, fs))

	cfg := wiki.Config{Brand: wiki.Brand{Name: "okf-wiki", Sub: "docs", Title: "Wiki"}}
	var diff wiki.WikiDiff
	var err error

	if *gitBase != "" {
		bundle := *content
		if bundle == "" && fs.NArg() > 0 {
			bundle = fs.Arg(0)
		}
		if bundle == "" {
			bundle, err = wiki.DetectContent(nil)
			if err != nil {
				fatal(fmt.Errorf("no --content given and auto-detection failed: %w", err))
			}
		}
		diff, err = wiki.DiffGitBase(bundle, *repo, *gitBase, cfg)
		if err != nil {
			fatal(err)
		}
	} else {
		bDir, hDir := *baseDir, *headDir
		if bDir == "" && fs.NArg() > 0 {
			bDir = fs.Arg(0)
		}
		if hDir == "" && fs.NArg() > 1 {
			hDir = fs.Arg(1)
		}
		if bDir == "" || hDir == "" {
			fatal(fmt.Errorf("usage: okf-wiki diff BASE HEAD, or okf-wiki diff --git-base REF --content DIR"))
		}
		baseSnap, err := wiki.LoadDiffSnapshot(bDir, cfg)
		if err != nil {
			fatal(err)
		}
		headSnap, err := wiki.LoadDiffSnapshot(hDir, cfg)
		if err != nil {
			fatal(err)
		}
		diff = wiki.DiffSnapshots(baseSnap, headSnap)
	}

	switch {
	case *asJSON:
		b, err := json.MarshalIndent(diff, "", "  ")
		if err != nil {
			fatal(err)
		}
		fmt.Println(string(b))
	case *asMarkdown:
		fmt.Print(diff.FormatMarkdown())
	default:
		fmt.Print(diff.FormatText())
	}

	if *failOnReg && diff.HasRegressions() {
		os.Exit(1)
	}
}
