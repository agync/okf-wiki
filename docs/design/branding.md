---
type: Design
title: Branding and theming
description: The default theme, what a theme may change, and how an override is layered over it.
tags: [design, branding, theme]
---

# Branding and theming

okf-wiki ships with a theme called `paper`: a white ground, near-black ink, one
green accent, pill controls, and a two-face split where Figtree carries
everything read as language and Inter carries everything meant to be operated.
The default is embedded in the binary, so the binary alone renders a complete,
offline, self-contained site.

A theme is a directory, not a build step. `--theme DIR` layers a directory over
the embedded default, so re-skinning a wiki is a mount and an environment
variable rather than a rebuild and a new image.

## What a theme owns, and what it does not

A theme owns appearance: the stylesheet, the design tokens, the fonts, the
favicon and header mark, the shell template, and optionally the two client
scripts. It does not own the renderer. What a theme may not change is the
document contract:

- the class names and ids the clients look for, listed in the stylesheet's header
  comment
- the template fields listed below
- the search index pair, `search-index.json` and `search-content.json`, and
  their shape
- the mermaid contract: `pre.mermaid` in, rendered SVG plus a lightbox out
- the chart contract: `figure.chart` with a `.chart-view` and a `.chart-spec`
  JSON script in, Vega-Lite SVG out, coloured from the `--chart-*` tokens

That split is the point. A theme that only wants a different skin restyles the
class names and never touches `template.html`; a theme that wants a different
layout replaces the template and inherits the stylesheet.

## Brand configuration

Set by flag or environment variable, and independent of the theme:

- `--brand` / `OKF_WIKI_BRAND`: the wordmark. A trailing period is split out and
  handed to the template as a separate field, which a theme may paint in its
  accent.
- `--brand-sub` / `OKF_WIKI_BRAND_SUB`: the small label beside the wordmark.
- `--version-tag` / `OKF_WIKI_VERSION_TAG`: a freeform version label shown as a
  pill beside the wordmark, for a release tag, a build name, or anything else
  that names this deployment. Empty shows nothing.
- `--title` / `OKF_WIKI_TITLE`: the document title suffix.
- `--sections`: section order as comma-separated `id:Title` pairs.
- `--nav-links` / `OKF_WIKI_NAV_LINKS`: links in the header, comma-separated as
  `Label=URL` pairs. An external target opens in a new tab and is marked with an
  arrow; an in-bundle path resolves as a body link and opens in the same tab. On
  a phone the links move into the drawer, the in-wiki ones first under "On this
  wiki" and the rest under "Elsewhere".

On a phone the header holds the brand and three controls: the graph, search and
the theme toggle, each a 44px target. The width toggle hides at 860px and below,
where the layout is already one column, and at 620px and below the bundle
download moves into the drawer as a labelled row. The graph view has no drawer,
so it keeps the download and hides its own graph control instead. The drawer
opens with a header of its own: the brand, linking home, and a close button,
which takes focus when the drawer opens.

## The template contract

`template.html` is `html/template` and may rely on any of these fields:

| Field | What it holds |
| :--- | :--- |
| `{{.Title}}` | the page title |
| `{{.Description}}` | the page summary for the meta description: the frontmatter description, else the first body paragraph cut to 160 characters, else the title; never empty |
| `{{.Lead}}` | the paragraph under the title: the frontmatter description, empty when there is none or when it repeats the title |
| `{{.Kicker}}` | an eyebrow label above the title, empty on ordinary pages |
| `{{.TitleHTML}}` | trusted H1 markup replacing the title when set, today only on synthetic pages |
| `{{.TitleLong}}` | true when the title runs past 40 characters, so the default sets the heading one display size smaller with `title-long` |
| `{{.Body}}` `{{.TOC}}` `{{.Meta}}` `{{.Nav}}` `{{.Breadcrumb}}` | the rendered document, already trusted HTML |
| `{{.TopNav}}` | the header's links in configured order, empty when none are set |
| `{{.TopNavInternal}}` `{{.TopNavExternal}}` | the same links split by kind, for the drawer |
| `{{.TOCList}}` | the heading entries as a bare list, for a sidebar column or dropdown; empty, like `{{.TOC}}`, with fewer than two headings |
| `{{.PrevNext}}` | the previous/next cards for the section, empty when the page stands alone |
| `{{.Connections}}` | the page's static backlinks and Local graph panel, empty on synthetic pages |
| `{{.Base}}` | the URL prefix, with a trailing slash; absolute online, relative to `{{.DocBase}}` offline |
| `{{.HomeHref}}` | the brand anchor's target: `Base` for a single bundle, the tree base for a wiki or group of a multi-site tree; `index.html` offline |
| `{{.SearchBase}}` | the URL prefix the search index is fetched from: the same as `Base` for a single bundle, the tree base for a wiki of a multi-site tree |
| `{{.DocBase}}` | offline only: the relative path from this page to the render root, for the document `<base>`; empty online |
| `{{.PageHref}}` | offline only: this page's own path under the render root, for in-document links; empty online |
| `{{.Offline}}` | true when the page is written for opening without a server |
| `{{.HasMermaid}}` | true when this page carries a diagram; the default template does not need it, since `diagrams.js` loads the runtime itself |
| `{{.HasCharts}}` | true when this page carries a chart, so the template loads `charts.js` only there |
| `{{.HasGalleries}}` | true when this page carries a gallery, so the template loads `gallery.js` only there |
| `{{.GraphBase}}` `{{.GraphHref}}` | where the graph catalogue is fetched and where the graph page lives |
| `{{.BundleHref}}` | the wiki's own `okf-bundle.zip`, empty without `--bundle`, and on a group index and the graph view of a group-rooted tree |
| `{{.MarkdownHref}}` `{{.LLMSHref}}` `{{.ManifestHref}}` `{{.MCPHref}}` | agent discovery link targets: the sibling `.md` source (empty on synthetic pages), `llms.txt`, `pages.json`, and the configured or active MCP endpoint (empty when unset or offline) |
| `{{.AssetVersion}}` | the resolved theme's content hash |
| `{{.BrandName}}` `{{.BrandTail}}` `{{.BrandSub}}` `{{.BrandTitle}}` | the configured brand |
| `{{.VersionTag}}` | a freeform version label beside the wordmark, empty when unset |
| `{{.ThemeName}}` `{{.ThemeVersion}}` | the resolved theme's identity |
| `{{.QuickJSON}}` | the search modal's quick-link list, as a JS value |
| `{{.Slot "name"}}` | a named fragment from the manifest's `slots` |

A theme never hardcodes `/wiki/`. Every asset and page link hangs off
`{{.Base}}`, and the clients read the same value from `window.__WIKI_BASE`, so
`--base` relocates the whole site rather than only its markup. The search client
reads its index location from `window.__WIKI_SEARCH`, which equals
`window.__WIKI_BASE` for a single bundle and is the tree base for a wiki of a
multi-site tree, where one aggregate index spans every wiki. The brand anchor
targets `{{.HomeHref}}`, which is `{{.Base}}` for a single bundle and the tree
base for a page of a tree, so one brand stands for the whole deployment rather
than for the wiki the reader happens to be in. A theme that keeps the default
template gets all three for free; one that hardcodes `{{.Base}}` for the brand
keeps a single bundle's behaviour and gets the local wiki's home in a tree.

In an offline render `{{.Base}}` is relative to `{{.DocBase}}`, which the
default template writes into a `<base>` element. `{{.HomeHref}}` then names
`index.html`, because a directory URL opens a listing on `file://`. The renderer
rewrites fragment-only `<a href="#...">` links in the finished page, so a theme's
own HTML links are covered. A theme's inline script that builds a fragment link
at runtime must use `{{.PageHref}}`; the default heading permalink does.

## Two accessibility fixes, deliberately not reproduced

The design this theme is drawn from has a documented focus ring at 2.52:1 on its
own page ground and a success colour 0.01 under the text floor on the one status
surface it actually renders. `paper` does not reproduce either, and the numbers
are in `tokens.css` next to the values. A third change is structural: that
design used one hairline for decorative card outlines and for control boundaries,
so a control's only boundary sat at 1.26:1. Here the decorative rule and the
control boundary are separate tokens and only the latter is held to 3:1.

## See also

- [`reference/themes.md`](../reference/themes.md): the manifest, the resolution
  order, and how to write one
- [`usage/container.md`](../usage/container.md): mounting a theme into the
  container
