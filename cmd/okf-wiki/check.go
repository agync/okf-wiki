package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/agync/okf-wiki/internal/wiki"
)

func runCheck(args []string) {
	fs := flag.NewFlagSet("check", flag.ExitOnError)
	content := fs.String("content", env("OKF_WIKI_CONTENT", ""), "OKF bundle to check")
	repo := fs.String("repo", env("OKF_WIKI_REPO", ""), "repository root for code-drift checks")
	profile := fs.String("profile", "default", "policy profile: default, docs, or research")
	dupThreshold := fs.Float64("duplicate-threshold", wiki.DefaultDuplicateThreshold, "similarity threshold for near-duplicate subjects")
	asJSON := fs.Bool("json", false, "write JSON report")
	asSARIF := fs.Bool("sarif", false, "write SARIF 2.1.0 report")
	strict := fs.Bool("strict", false, "exit 1 on warnings as well as errors")
	exitZero := fs.Bool("exit-zero", false, "always exit 0 after writing findings")
	fs.Parse(reorderArgs(args, fs))

	if *content == "" && fs.NArg() > 0 {
		*content = fs.Arg(0)
	}
	if *content == "" {
		detected, err := wiki.DetectContent(nil)
		if err != nil {
			fatal(fmt.Errorf("no --content given and auto-detection failed: %w", err))
		}
		*content = detected
	}
	prof := wiki.CheckProfile(*profile)
	switch prof {
	case wiki.ProfileDefault, wiki.ProfileDocs, wiki.ProfileResearch:
	default:
		fatal(fmt.Errorf("unknown profile %q: use default, docs, or research", *profile))
	}

	r, err := wiki.New(wiki.Config{
		Content: *content,
		Repo:    *repo,
		Brand:   wiki.Brand{Name: "okf-wiki", Sub: "docs", Title: "Wiki"},
	})
	if err != nil {
		fatal(err)
	}
	rep := r.Check(wiki.CheckOptions{
		Repo:               *repo,
		Profile:            prof,
		Strict:             *strict,
		DuplicateThreshold: *dupThreshold,
	})

	switch {
	case *asSARIF:
		b, err := rep.SARIF()
		if err != nil {
			fatal(err)
		}
		fmt.Println(string(b))
	case *asJSON:
		b, err := json.MarshalIndent(rep, "", "  ")
		if err != nil {
			fatal(err)
		}
		fmt.Println(string(b))
	default:
		fmt.Print(rep.FormatText())
	}

	if *exitZero {
		return
	}
	if rep.Errors > 0 || (*strict && rep.Warnings > 0) {
		os.Exit(1)
	}
}
