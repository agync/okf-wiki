// Command okf-wiki renders an Open Knowledge Format (OKF v0.3) bundle into a
// branded, searchable static wiki and serves it locally. It is designed to run
// either directly or as a container: point it at a mounted content directory and
// it renders and serves the whole bundle.
//
//	okf-wiki serve --content ./docs
//	okf-wiki render --content ./docs --out ./public
//
// Configuration resolves flags > environment (OKF_WIKI_*) > defaults. If
// --content is omitted, the content directory is auto-detected from the
// container's bind mounts.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/agync/okf-wiki/internal/wiki"
)

// Version is the binary's release. Release Please bumps this constant in the
// release pull request, so keep the form `const Version = "x.y.z"`.
const Version = "1.9.0"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "render":
		runRender(os.Args[2:])
	case "serve":
		runServe(os.Args[2:])
	case "detect":
		runDetect(os.Args[2:])
	case "search":
		runSearch(os.Args[2:])
	case "similar":
		runSimilar(os.Args[2:])
	case "check":
		runCheck(os.Args[2:])
	case "diff":
		runDiff(os.Args[2:])
	case "rules":
		runRules(os.Args[2:])
	case "mcp":
		runMCP(os.Args[2:])
	case "version", "-v", "--version":
		fmt.Printf("okf-wiki %s\n", Version)
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "okf-wiki: unknown command %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `okf-wiki `+Version+` - render and serve an OKF wiki

usage:
  okf-wiki serve  [CONTENT [OUT]] [flags]   render, then serve until interrupted
  okf-wiki render [CONTENT [OUT]] [flags]   render only
  okf-wiki detect [flags]   print the auto-detected content directory
  okf-wiki search QUERY     search a rendered site
  okf-wiki similar [flags]  plan a capture against an existing bundle
  okf-wiki check [CONTENT] [flags]  validate OKF v0.3, provenance and code-drift
  okf-wiki diff [BASE HEAD] [flags] compare two bundles, renders, or a Git ref
  okf-wiki rules [flags]    return verbatim rules matching a path, type or task
  okf-wiki mcp              serve search over MCP stdio or a separate HTTP port
  okf-wiki version

  render and serve accept the content directory and the output directory
  positionally, in that order, and they may be mixed with flags in any order.
  A flag or an environment variable still wins.

flags (render):
  --content DIR      OKF bundle to render (auto-detected if omitted)
  --multi-site       treat the content directory as a tree of wikis: each
                     directory holding an index.md is a wiki and the rest get
                     a generated index of their children
  --bundle           offer the source bundle as okf-bundle.zip (default false)
  --out DIR          output directory (default: .scratch/wiki)
  --base PATH        URL prefix the wiki is served under (default "/wiki/")
  --lang TAG         language the pages declare, e.g. de or pt-BR (default "en")
  --repo DIR         repository root exposed read-only at /repo/ (optional)
  --vendor DIR       directory holding the diagram and chart bundles (required
                     if the bundle has either, or the render is not offline)
  --theme DIR        theme directory layered over the embedded default (optional)
  --brand STR        brand wordmark (default "okf-wiki")
  --brand-sub STR    brand subtitle (default "docs")
  --version-tag STR  freeform version label beside the wordmark (optional)
  --title STR        document title suffix (default "Wiki")
  --sections LIST    section order as id:Title pairs, comma-separated
  --nav-links LIST   header links as Label=URL pairs, comma-separated
  --mcp-url URL      advertise an MCP endpoint URL in HTML, llms.txt,
                     pages.json, and HTTP Link headers (optional)

flags (search):
  --out DIR          render output root (default: .scratch/wiki)
  --base PATH        URL prefix the site was rendered under (default "/wiki/")
  --json             write JSON
  --limit N          maximum results, 1 through 20 (default 5)
  --site SITE        filter by wiki title or site key
  --tag TAG          filter by page tag
  --section SECTION  filter by section title

flags (similar):
  --content DIR      OKF bundle to plan against (auto-detected if omitted)
  --text FILE        draft to plan, or - for stdin; words on the command line
                     are used when --text is absent
  --top N            subject candidates to return, 1 through 20 (default 5)
  --min-score F      update threshold, 0 uses the default
  --base PATH        URL prefix for links in the response (default "/wiki/")
  --json             write JSON

flags (mcp):
  --out DIR          render output root (default: .scratch/wiki)
  --base PATH        URL prefix the site was rendered under (default "/wiki/")
  --public-url URL   absolute URL the local render base is published at;
                     result links use it (not with --source)

flags (serve adds):
  --addr HOST:PORT listen address (default 127.0.0.1:8080, loopback only)
  --open           open a browser (default false; off in containers)
  --watch          re-render when the bundle or theme changes
  --watch-interval DURATION  how often --watch polls for changes (default 1s)
  --mcp            also serve the read-only MCP endpoint under the base
                   (default false; no authentication)
  --mcp-prefix STR path segment between the base and mcp; "" mounts at
                   <base>/mcp (default "_")
  --public-url URL absolute URL the base is published at; MCP result
                   links use it
  --trust-forwarded
                   build MCP result links from Forwarded or
                   X-Forwarded-Host, -Proto and -Prefix when no
                   --public-url is set; only behind a proxy that sets them

serve drains in-flight requests on SIGINT or SIGTERM before exiting, which is
what a container stop sends. A request part way through a body is finished
rather than cut.

environment: OKF_WIKI_CONTENT, OKF_WIKI_OUT, OKF_WIKI_BASE,
  OKF_WIKI_LANG, OKF_WIKI_REPO, OKF_WIKI_VENDOR, OKF_WIKI_THEME,
  OKF_WIKI_BRAND, OKF_WIKI_BRAND_SUB, OKF_WIKI_VERSION_TAG, OKF_WIKI_TITLE,
  OKF_WIKI_SECTIONS, OKF_WIKI_NAV_LINKS,
  OKF_WIKI_ADDR, OKF_WIKI_OPEN, OKF_WIKI_WATCH, OKF_WIKI_WATCH_INTERVAL,
  OKF_WIKI_MULTI_SITE, OKF_WIKI_BUNDLE, OKF_WIKI_MCP, OKF_WIKI_MCP_PREFIX,
  OKF_WIKI_MCP_URL, OKF_WIKI_PUBLIC_URL, OKF_WIKI_TRUST_FORWARDED, OKF_WIKI_ACCESS_LOG
`)
}

func runRender(args []string) {
	fs := flag.NewFlagSet("render", flag.ExitOnError)
	cfg := bindCommon(fs)
	fs.Parse(reorderArgs(args, fs))
	applyPositional(fs, cfg)
	if err := doRender(cfg); err != nil {
		fatal(err)
	}
}

func runServe(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	cfg := bindCommon(fs)
	addr := fs.String("addr", env("OKF_WIKI_ADDR", wiki.DefaultAddr), "listen address")
	open := fs.Bool("open", envBool("OKF_WIKI_OPEN", false), "open a browser")
	watch := fs.Bool("watch", envBool("OKF_WIKI_WATCH", false), "re-render when the bundle or theme changes")
	watchInterval := fs.Duration("watch-interval", envDuration("OKF_WIKI_WATCH_INTERVAL", time.Second), "how often to poll for changes with --watch")
	mcp := fs.Bool("mcp", envBool("OKF_WIKI_MCP", false), "serve the read-only MCP endpoint under the base")
	mcpPrefix := fs.String("mcp-prefix", envAllowEmpty("OKF_WIKI_MCP_PREFIX", "_"), "path segment before mcp; empty mounts at <base>/mcp")
	publicURL := fs.String("public-url", env("OKF_WIKI_PUBLIC_URL", ""), "absolute URL the base is published at, for MCP result links")
	trustForwarded := fs.Bool("trust-forwarded", envBool("OKF_WIKI_TRUST_FORWARDED", false), "derive MCP result links from a proxy's forwarded headers")
	accessLog := fs.String("access-log", env("OKF_WIKI_ACCESS_LOG", ""), "append JSONL MCP retrieval receipts to this file")
	fs.Parse(reorderArgs(args, fs))
	applyPositional(fs, cfg)
	prefix, err := wiki.NormalizeMCPPrefix(*mcpPrefix)
	if err != nil {
		fatal(err)
	}
	if err := resolveServeMCP(cfg, *mcp, prefix, *publicURL); err != nil {
		fatal(err)
	}
	if err := doRender(cfg); err != nil {
		fatal(err)
	}
	if *watch {
		// The server reads from disk on every request and asks for
		// revalidation, so a re-render is live on the next load with nothing
		// restarted. The goroutine lives as long as the process; serve blocks
		// until a signal, and the process ends after it.
		go wiki.Watch(context.Background(), wiki.WatchOptions{
			Content:  cfg.Content,
			ThemeDir: cfg.ThemeDir,
			Interval: *watchInterval,
			Render:   func() error { return reRender(*cfg) },
		})
		fmt.Println("okf-wiki: watching the bundle and theme for changes")
	}
	absRepo := ""
	if cfg.Repo != "" {
		var err error
		absRepo, err = absPath(cfg.Repo)
		if err != nil {
			fatal(err)
		}
	}
	opts := wiki.ServeOptions{
		OutDir:    cfg.Out,
		Base:      cfg.Base,
		RepoRoot:  absRepo,
		Addr:      *addr,
		Open:      *open,
		MCPPrefix: prefix,
		MCPURL:    cfg.MCPURL,
	}
	if *mcp {
		s, err := newLocalMCPServer(cfg.Out, cfg.Base, *publicURL, *trustForwarded)
		if err != nil {
			fatal(err)
		}
		s.accessLogPath = *accessLog
		opts.MCP = s.httpHandler()
	}
	if err := wiki.Serve(opts); err != nil {
		fatal(err)
	}
}

func resolveServeMCP(cfg *wiki.Config, mcp bool, prefix, publicURL string) error {
	if mcp && cfg.Offline {
		return fmt.Errorf("offline mode has no server; drop --mcp")
	}
	if cfg.Offline && strings.TrimSpace(cfg.MCPURL) != "" {
		return fmt.Errorf("offline mode has no server; drop --mcp-url")
	}
	mcpURL, err := wiki.ValidateMCPURL(cfg.MCPURL)
	if err != nil {
		return err
	}
	cfg.MCPURL = mcpURL
	if mcp && cfg.MCPURL == "" {
		resolved, err := serveMCPURL(cfg.Base, prefix, publicURL)
		if err != nil {
			return err
		}
		cfg.MCPURL = resolved
	}
	return nil
}

func serveMCPURL(base, prefix, publicURL string) (string, error) {
	if strings.TrimSpace(publicURL) != "" {
		u, err := wiki.ParseBaseURL(publicURL)
		if err != nil {
			return "", fmt.Errorf("--public-url: %w", err)
		}
		if prefix != "" {
			u.Path += prefix + "/mcp"
		} else {
			u.Path += "mcp"
		}
		return u.String(), nil
	}
	return (&url.URL{Path: wiki.MCPPath(base, prefix)}).EscapedPath(), nil
}

// reRender renders the configured bundle again into its output directory. It is
// the reload path, so it does not print the render summary: the next request
// shows the result, and Watch reports a failure. Warnings are printed on every
// reload, because the reload is where an author sees them while editing.
func reRender(cfg wiki.Config) error {
	r, err := wiki.New(cfg)
	if err != nil {
		return err
	}
	if cfg.MultiSite {
		_, err := r.RenderSites(cfg.Out)
		reportSkipped(r)
		reportTitleWarnings(os.Stderr, r)
		reportGalleryWarnings(os.Stderr, r)
		reportFrontmatterWarnings(os.Stderr, r)
		return err
	}
	if err := r.RenderAll(cfg.Out); err != nil {
		return err
	}
	reportTitleWarnings(os.Stderr, r)
	reportGalleryWarnings(os.Stderr, r)
	reportFrontmatterWarnings(os.Stderr, r)
	return nil
}

// reportSkipped names each wiki a tree render left out and why. A skipped wiki
// means a stale link or unreadable bundle somewhere in the tree, which the
// operator needs to see; the render itself still succeeded.
func reportSkipped(r *wiki.Renderer) {
	for _, s := range r.SkippedSites() {
		fmt.Fprintf(os.Stderr, "okf-wiki: skipped %s: %v\n", s.Rel, s.Err)
	}
}

// titleWarningShown is how many long titles a render names before it counts the
// rest. A bundle can carry a thousand of them, and the point is the pattern,
// not a list.
const titleWarningShown = 10

// galleryWarningShown is how many gallery items a render names before it
// counts the rest. A bundle can carry a thousand galleries, and the point is
// the pattern, not a list.
const galleryWarningShown = 10

// reportGalleryWarnings names the gallery items a render could not honour, the
// same way title warnings are named. It writes to stderr and leaves the exit
// status alone: the render succeeded, and the fix belongs to the bundle.
func reportGalleryWarnings(w io.Writer, r *wiki.Renderer) {
	warnings := r.GalleryWarnings()
	for i, warning := range warnings {
		if i == galleryWarningShown {
			remaining := len(warnings) - galleryWarningShown
			if remaining == 1 {
				fmt.Fprintln(w, "okf-wiki: warning: 1 more gallery item could not be honoured")
			} else {
				fmt.Fprintf(w, "okf-wiki: warning: %d more gallery items could not be honoured\n", remaining)
			}
			return
		}
		fmt.Fprintf(w, "okf-wiki: warning: page %s: %s\n", warning.Page, warning.Detail)
	}
}

const frontmatterWarningShown = 10

// reportFrontmatterWarnings names the frontmatter entries and fields ignored
// because they have an invalid shape or lack a required key.
func reportFrontmatterWarnings(w io.Writer, r *wiki.Renderer) {
	warnings := r.FrontmatterWarnings()
	for i, warning := range warnings {
		if i == frontmatterWarningShown {
			remaining := len(warnings) - frontmatterWarningShown
			if remaining == 1 {
				fmt.Fprintln(w, "okf-wiki: warning: 1 more frontmatter entry was ignored")
			} else {
				fmt.Fprintf(w, "okf-wiki: warning: %d more frontmatter entries were ignored\n", remaining)
			}
			return
		}
		fmt.Fprintf(w, "okf-wiki: warning: page %s: %s\n", warning.Page, warning.Detail)
	}
}

// reportTitleWarnings names the pages whose title cannot work as a name. It
// writes to stderr and leaves the exit status alone: the render succeeded, and
// the fix belongs to the bundle rather than to the build.
func reportTitleWarnings(w io.Writer, r *wiki.Renderer) {
	warnings := append([]wiki.TitleWarning(nil), r.TitleWarnings()...)
	sort.Slice(warnings, func(i, j int) bool { return warnings[i].Page < warnings[j].Page })
	for i, warning := range warnings {
		if i == titleWarningShown {
			more := len(warnings) - titleWarningShown
			if more == 1 {
				fmt.Fprintln(w, "okf-wiki: warning: 1 more page has a title that cannot work as a name")
			} else {
				fmt.Fprintf(w, "okf-wiki: warning: %d more pages have a title that cannot work as a name\n", more)
			}
			return
		}
		if warning.LineBreak {
			fmt.Fprintf(w, "okf-wiki: warning: page %s has a line break in its title; keep it to one line and put the rest in description\n", warning.Page)
			continue
		}
		fmt.Fprintf(w, "okf-wiki: warning: page %s has a %d-character title; keep it to %d or fewer and put the summary in description\n",
			warning.Page, warning.Length, wiki.TitleWarningMax)
	}
}

func runDetect(args []string) {
	fs := flag.NewFlagSet("detect", flag.ExitOnError)
	fs.Parse(args)
	dir, err := wiki.DetectContent(nil)
	if err != nil {
		fatal(err)
	}
	fmt.Println(dir)
}

func bindCommon(fs *flag.FlagSet) *wiki.Config {
	c := &wiki.Config{}
	fs.StringVar(&c.Content, "content", env("OKF_WIKI_CONTENT", ""), "OKF bundle to render")
	fs.StringVar(&c.Out, "out", env("OKF_WIKI_OUT", ".scratch/wiki"), "output directory")
	fs.StringVar(&c.Base, "base", env("OKF_WIKI_BASE", wiki.DefaultBase), "URL prefix the wiki is served under")
	fs.StringVar(&c.Lang, "lang", env("OKF_WIKI_LANG", wiki.DefaultLang), "language the pages declare, e.g. de or pt-BR")
	fs.StringVar(&c.Repo, "repo", env("OKF_WIKI_REPO", ""), "repository root for /repo/")
	fs.StringVar(&c.VendorDir, "vendor", env("OKF_WIKI_VENDOR", "mermaid"), "directory holding the mermaid and Vega-Lite bundles")
	fs.StringVar(&c.ThemeDir, "theme", env("OKF_WIKI_THEME", ""), "theme directory layered over the embedded default")
	fs.StringVar(&c.Brand.Name, "brand", env("OKF_WIKI_BRAND", "okf-wiki"), "brand wordmark")
	fs.StringVar(&c.Brand.Sub, "brand-sub", env("OKF_WIKI_BRAND_SUB", "docs"), "brand subtitle")
	fs.StringVar(&c.Brand.VersionTag, "version-tag", env("OKF_WIKI_VERSION_TAG", ""), "freeform version label beside the wordmark")
	fs.StringVar(&c.Brand.Title, "title", env("OKF_WIKI_TITLE", "Wiki"), "document title suffix")
	fs.StringVar(&c.Brand.Sections, "sections", env("OKF_WIKI_SECTIONS", ""), "section order as id:Title pairs")
	fs.StringVar(&c.Brand.NavLinks, "nav-links", env("OKF_WIKI_NAV_LINKS", ""), "header links as Label=URL pairs")
	fs.BoolVar(&c.MultiSite, "multi-site", envBool("OKF_WIKI_MULTI_SITE", false), "treat the content directory as a tree of wikis")
	fs.BoolVar(&c.InlineGraph, "graph-inline", envBool("OKF_WIKI_GRAPH_INLINE", false), "embed the graph catalogue in the graph page")
	fs.BoolVar(&c.Offline, "offline", envBool("OKF_WIKI_OFFLINE", false), "write a portable folder for opening from file://")
	fs.BoolVar(&c.Bundle, "bundle", envBool("OKF_WIKI_BUNDLE", false), "offer the source bundle as okf-bundle.zip")
	fs.StringVar(&c.MCPURL, "mcp-url", env("OKF_WIKI_MCP_URL", ""), "advertise an MCP endpoint URL in discovery metadata")
	return c
}

// doRender renders the configured bundle into its output directory. It resolves
// the content directory when none was given and records it back on cfg, so a
// caller that then watches the bundle knows what to watch.
func doRender(cfg *wiki.Config) error {
	if cfg.Content == "" {
		detected, err := wiki.DetectContent(nil)
		if err != nil {
			return fmt.Errorf("no --content given and auto-detection failed: %w", err)
		}
		fmt.Printf("okf-wiki: auto-detected content at %s\n", detected)
		cfg.Content = detected
	}
	r, err := wiki.New(*cfg)
	if err != nil {
		return err
	}
	theme := r.Theme()
	site, err := cfg.SiteDir(cfg.Out)
	if err != nil {
		return err
	}
	if cfg.MultiSite {
		wikis, err := r.RenderSites(cfg.Out)
		if err != nil {
			return err
		}
		fmt.Printf("okf-wiki: rendered %d wikis from %s -> %s\n", wikis, cfg.Content, site)
		fmt.Printf("okf-wiki: theme %s %s (%s), base %s\n", theme.Name, theme.Version, theme.Source, cfg.Base)
		reportSkipped(r)
		reportTitleWarnings(os.Stderr, r)
		reportGalleryWarnings(os.Stderr, r)
		reportFrontmatterWarnings(os.Stderr, r)
		return nil
	}
	if err := r.RenderAll(cfg.Out); err != nil {
		return err
	}
	total := 0
	for _, s := range r.Sections() {
		total += len(s.Pages)
	}
	fmt.Printf("okf-wiki: rendered %d pages from %s -> %s\n", total, cfg.Content, site)
	fmt.Printf("okf-wiki: theme %s %s (%s), base %s\n", theme.Name, theme.Version, theme.Source, cfg.Base)
	reportTitleWarnings(os.Stderr, r)
	reportGalleryWarnings(os.Stderr, r)
	reportFrontmatterWarnings(os.Stderr, r)
	return nil
}

// applyPositional fills Content and Out from the positional arguments, which
// are accepted so the paths can be given without their flag names.
//
// Whether a value was stated explicitly is decided by fs.Visit, not by testing
// the resolved value. The default for --out is a real path, so the old
// `cfg.Out == ""` test could never be true and the second positional was
// silently discarded while the command still reported success. An explicit
// --out or OKF_WIKI_OUT still wins, which is the documented precedence.
func applyPositional(fs *flag.FlagSet, cfg *wiki.Config) {
	given := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { given[f.Name] = true })
	if _, ok := os.LookupEnv("OKF_WIKI_CONTENT"); ok {
		given["content"] = true
	}
	if _, ok := os.LookupEnv("OKF_WIKI_OUT"); ok {
		given["out"] = true
	}
	if fs.NArg() > 0 && !given["content"] {
		cfg.Content = fs.Arg(0)
	}
	if fs.NArg() > 1 && !given["out"] {
		cfg.Out = fs.Arg(1)
	}
}

func env(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

// envAllowEmpty is env without the non-empty rule: here a variable set to ""
// is a value, because an empty MCP prefix is a real choice.
func envAllowEmpty(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return def
}

func envBool(key string, def bool) bool {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return def
	}
	switch strings.ToLower(v) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

// envDuration reads a Go duration ("500ms", "2s") from the environment, falling
// back to the default when unset or unparseable. An unparseable value is not an
// error here: the flag default was already validated by the flag package when it
// was set on the command line, and an environment variable is a convenience.
func envDuration(key string, def time.Duration) time.Duration {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return def
	}
	return d
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "okf-wiki: %v\n", err)
	os.Exit(1)
}

// reorderArgs lets positional paths coexist with flags regardless of order.
func reorderArgs(args []string, fs *flag.FlagSet) []string {
	var flags, positional []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if len(a) > 0 && a[0] == '-' {
			flags = append(flags, a)
			if !strings.ContainsRune(a, '=') && i+1 < len(args) && !isBoolFlag(fs, a) {
				flags = append(flags, args[i+1])
				i++
			}
			continue
		}
		positional = append(positional, a)
	}
	return append(flags, positional...)
}

// isBoolFlag reports whether a flag takes no value, so the argument after it is
// a positional rather than its value. It asks the flag set rather than keeping a
// list: the list drifted, and --watch and --multi-site were boolean flags it did
// not know, so each ate the argument that followed it.
func isBoolFlag(fs *flag.FlagSet, a string) bool {
	name := strings.TrimLeft(a, "-")
	if f := fs.Lookup(name); f != nil {
		if b, ok := f.Value.(interface{ IsBoolFlag() bool }); ok {
			return b.IsBoolFlag()
		}
		return false
	}
	// -h and --help are answered by the flag package itself rather than
	// declared, and take no value.
	return name == "h" || name == "help"
}

func absPath(p string) (string, error) {
	if p == "" {
		return "", nil
	}
	return filepath.Abs(p)
}
