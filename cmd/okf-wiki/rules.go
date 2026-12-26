package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"strings"

	"github.com/agync/okf-wiki/internal/wiki"
)

func runRules(args []string) {
	fs := flag.NewFlagSet("rules", flag.ExitOnError)
	out := fs.String("out", env("OKF_WIKI_OUT", ".scratch/wiki"), "render output directory")
	base := fs.String("base", env("OKF_WIKI_BASE", wiki.DefaultBase), "URL prefix the wiki was rendered under")
	pathArg := fs.String("path", "", "repository or file path being edited")
	pageType := fs.String("type", "", "page or rule type filter")
	tag := fs.String("tag", "", "comma-separated tag filter")
	task := fs.String("task", "", "task summary or keywords")
	includeDraft := fs.Bool("include-draft", false, "include draft rules")
	asJSON := fs.Bool("json", false, "write JSON response")
	fs.Parse(reorderArgs(args, fs))

	site, err := wiki.Config{Base: *base}.SiteDir(*out)
	if err != nil {
		fatal(err)
	}
	idx, err := wiki.LoadRulesIndex(site)
	if err != nil {
		fatal(err)
	}
	var tags []string
	for _, t := range strings.Split(*tag, ",") {
		if tt := strings.TrimSpace(t); tt != "" {
			tags = append(tags, tt)
		}
	}
	resp := idx.Match(wiki.RulesQuery{
		Path:         *pathArg,
		PageType:     *pageType,
		Tags:         tags,
		Task:         *task,
		IncludeDraft: *includeDraft,
	})
	if *asJSON {
		b, err := json.MarshalIndent(resp, "", "  ")
		if err != nil {
			fatal(err)
		}
		fmt.Println(string(b))
		return
	}
	if len(resp.Rules) == 0 {
		fmt.Println("No matching rules.")
		return
	}
	for i, r := range resp.Rules {
		if i > 0 {
			fmt.Println()
		}
		fmt.Printf("# %s (%s)\n", r.Title, r.PageID)
		if len(r.AppliesTo) > 0 {
			fmt.Printf("applies_to: %s\n", strings.Join(r.AppliesTo, ", "))
		}
		fmt.Println()
		fmt.Println(r.Text)
	}
}
