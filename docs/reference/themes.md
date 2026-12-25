---
type: Reference
title: Themes
description: The theme manifest, how a theme is layered over the embedded default, and the asset and template contracts.
tags: [reference, theme, manifest]
---

# Themes

A theme is a directory. okf-wiki embeds one, and `--theme DIR` layers a
directory over it. Resolution happens once, before rendering, so a render never
reads a theme path and never resolves outside the theme directory.

## The manifest

A theme directory must contain a `theme.json`. Every field is optional: a
manifest with an empty `assets` map inherits the default wholesale, which is the
smallest useful theme there is.

```json
{
  "name": "acme",
  "version": "1.2.0",
  "description": "Acme house style.",
  "template": "template.html",
  "slots": { "head": "head.html", "bodyEnd": "body-end.html" },
  "assets": {
    "tokens.css": { "mode": "replace" },
    "fonts.css": { "mode": "inherit" },
    "wiki.css": { "mode": "replace" },
    "fonts/": { "mode": "replace" },
    "brand-mark.svg": { "mode": "replace" },
    "favicon.svg": { "mode": "inherit" },
    "search.js": { "mode": "inherit" },
    "graph.js": { "mode": "inherit" },
    "diagrams.js": { "mode": "drop" }
  }
}
```

### Fields

| Field | Meaning |
| :--- | :--- |
| `name` `version` | the theme's identity. An override that omits them keeps the default's. |
| `description` | one line, recorded in the output's `theme.json`. |
| `template` | path to the shell template, relative to the theme root. |
| `slots` | named fragments, reachable from the template as `{{.Slot "name"}}`. |
| `assets` | per-asset resolution, keyed by output path. |

### Asset modes

| Mode | Effect |
| :--- | :--- |
| `inherit` | take the default's file. This is the default when `mode` is omitted, and the behaviour for any key the manifest does not mention. |
| `replace` | use this theme's file or subtree. The file lives at `assets/<key>` in the theme directory. |
| `drop` | emit no file for that key. |

A key ending in `/` is a subtree. `"fonts/"` with `replace` swaps the whole font
directory in one line, and no file from the default's `fonts/` survives it,
which is what makes a face swap work without restating ten filenames.

## Resolution order

1. The embedded default is read as the base layer.
2. The override's manifest is read. Each `drop` and `replace` is applied over the
   base, in the order the keys are sorted.
3. The template and slots are taken from the topmost layer that declares them.
4. The resolved bytes are fingerprinted into the `?v=` asset version, so a theme
   edit always busts the browser cache. This is why the version differs between
   two themes even when they share a stylesheet.

A malformed manifest is a configuration error and fails the render rather than
shipping a broken page. So is a `replace` naming a file that is not in the
directory, a `mode` that is not one of the three above, and a template that does
not parse.

A template that parses but then fails against the page data is the same class of
error and fails the render too. Referring to a field that does not exist, or to a
method that panics on what it is given, is a mistake in the template rather than
in the content, and the error names the page and the theme so it can be found.
Parsing alone is not enough to prove a template works: a template is only fully
exercised when a page is rendered through it, which is what the render does.

## The asset contract

These are the keys the default theme publishes, and the ones worth replacing:

| Key | Role |
| :--- | :--- |
| `tokens.css` | design tokens. The cheapest thing to override, and usually the only thing a recolour needs. A long page title uses `--text-h1-long`, a display step below `--text-h1`, and falls back to `--text-h1` when a replaced copy lacks it. |
| `wiki.css` | layout and prose, bound to the class-name contract. |
| `fonts.css` | `@font-face` declarations, pointing at `fonts/`. |
| `fonts/` | the font files themselves. |
| `brand-mark.svg` `favicon.svg` | the header mark and the browser icon. |
| `search.js` | the search client. Theme-agnostic; the default's works unchanged. A replacement must keep the offline data-script branch, or search returns nothing from a `file://` folder. |
| `graph.js` | the graph view client. The graph page body loads it, not the template; a theme that inherits it keeps the drawing and its controls. |
| `diagrams.js` | the diagram runtime. The default's reads its palette from `--diagram-*` custom properties, so a theme that inherits it recolours every diagram by declaring those and nothing else. The default declares a light set in `:root` and redeclares the whole set under both dark grounds, since one value cannot serve both; a theme that declares them once gets one palette in both. It is loaded as a classic deferred script; a theme that changes the template should keep that or the diagram source stays unrendered. |
| `gallery.js` | the gallery client, loaded only on a page with a gallery (`{{.HasGalleries}}`). It turns the server-rendered figure stack into a staged carousel and opens the viewer with the whole gallery. |
| `charts.js` | the chart runtime, loaded only on a page with a chart (`{{.HasCharts}}`). The default's hands Vega-Lite `var(--chart-*)` references rather than colours: `--chart-1` to `--chart-6` for series, `--chart-ink`, `--chart-muted`, `--chart-grid` and `--chart-axis` for text and rules, and `--chart-font`. A theme recolours every chart by declaring those, and a drawn chart follows a theme toggle without being redrawn. The structural tokens point at `--color-*` tokens, so only the series need dark values. |

A theme may add keys the default does not have. A key only the default declares
cannot be removed except by dropping it. A theme that drops `graph.js` leaves
the view's toolbar inert, because the renderer writes the page body and the
controls rely on that client.

## The DOM contract

The default theme's `template.html` is the reference. If a theme keeps it and
only restyles, this section does not apply. If a theme replaces it, the renderer
still guarantees some HTML and the clients still look for specific ids, so
these are hard requirements rather than style.

A callout is a `note`, not a `region`, so it never joins the landmark
list, and it carries no `aria-label`: the visible title in
`.callout-title` is the accessible name, so a label repeating that
word would be announced twice. A table header cell is a `th` with
`scope="col"`, since goldmark writes no scope of its own.

### Ids the clients require

| Id | Needed by | If it is missing |
| :--- | :--- | :--- |
| `searchBtn` | `search.js` | the script throws on its first `addEventListener`, so search never initialises |
| `searchInput` `searchResults` `searchBackdrop` | `search.js` | search returns early and does nothing |
| `searchCloseBtn` | `search.js` | the modal opens and cannot be dismissed |
| `searchScope` | `search.js` | the All-wikis / This-wiki toggle of a multi-site tree is not offered; single-wiki search is unaffected |
| `searchGraph` | `search.js` | the selected search hit cannot open in the graph |
| `menuBtn` `drawerBackdrop` `sideDrawer` | the drawer script in the template | the drawer script throws, so the mobile menu and Escape-to-close both die |
| `drawerClose` | the drawer script in the template | the drawer has no close button of its own; the backdrop, Escape and the menu button still close it |
| `themeToggle` | the toggle script in the template | the toggle does not respond |
| `readingToggle` | the reading-mode script in the template | the full width reading mode does not toggle |
| `main` | the skip link's `href="#main"` | the skip link jumps nowhere |

The graph page body is rendered by the renderer, not by a theme template, so
its `graphApp` subtree, its SVG layers and the `graph.js` tag are present
without a theme doing anything. A theme that replaces `template.html` should
keep a control pointing at `{{.GraphHref}}`; without it the view still exists at
that URL but has no entry point. The body's ids are `graphApp`, `graphFilter`, `graphFiltersBtn`, `graphFilters`, `graphKind`, `graphTags`,
`graphTagsSummary`, `graphTagsMenu`, `graphSections`, `graphTagHubs`,
`graphDisplay`, `graphLabels`, `graphFit`, `graphClearFocus`, `graphDownload`, `graphStatus`,
`graphSvg`, `graphSectionLayer`, `graphEdges`, `graphNodes`, `graphList`,
`graphListStatus`, `graphListNodes`,
`graphListEdges`, `graphListNodesTitle`, `graphListEdgesTitle`, `graphDetails`,
`graphPath`, `graphPathFrom`, `graphPathTo`, `graphPathFind`, `graphPathClear`,
`graphPathStatus`, and the optional inline `graphData`.

The `{{.Connections}}` field is static page HTML. A template that omits it drops
the backlinks and the Local graph entry point, while the graph page itself
remains reachable from the header.

The paragraph under the title belongs to `{{.Lead}}`, which is empty when a page
has no description or its description repeats the title. `{{.Description}}` is
never empty, since it feeds the meta description: without a description it is the
first body paragraph, and without one of those the title. A template that writes
`{{.Description}}` under the title still works, and repeats the title on a page
with no description.

`{{.BundleHref}}` is the wiki's own `okf-bundle.zip`. It is empty when
`--bundle` is not set, and it is empty on a generated group index and on the
graph view of a tree whose root is a group. The default theme uses it twice: an
`.icon-btn.bundle-btn` in the header, and a labelled `.side-download` row in the
drawer, which replaces the header control at 620px and below. The graph view
has no drawer, so it keeps the header control there and hides its own
`.graph-btn` instead. A template that keeps neither drops the download, while
the file stays at that URL.

Agent discovery links in `<head>` use `{{.MarkdownHref}}` (the sibling `.md`
source, empty on synthetic pages), `{{.LLMSHref}}` (`llms.txt`),
`{{.ManifestHref}}` (`pages.json`) and `{{.MCPHref}}` (the configured or
active MCP endpoint, empty when unset or offline). The default template emits
them as `rel="alternate"`, `rel="describedby"` and `rel="mcp"` links.

`search.js` adds two nodes inside `#searchResults`: a `p.search-status` with
`role="status"` and `aria-live="polite"`, clipped out of the layout by the
stylesheet, carrying the result count and in a tree the wikis it came from, and
a wrapper that holds the rows. The count lives beside the rows rather than in
their subtree, which is rewritten on every keystroke and would otherwise be
re-announced with every render. Tab collects its candidates from the dialog on
each keypress for the same reason: the rows a list held from the open would name
are detached by then.

The four behaviours above, the drawer, the theme toggle, the pre-paint
restore that avoids a flash of the wrong ground, and the full width reading
mode, are **inline in the template**, not in a client file. A theme that
replaces `template.html` takes on all four.

Two things a theme must keep for the pre-paint restore to hold. It paints the
ground on `html` as well as `body`, because the canvas a browser shows between
documents is the root background; setting only `body` lets a dark page paint
white for an instant during navigation. And the restore sets `color-scheme` on
the root beside `data-theme`, so the browser's own default canvas is dark before
the stylesheet applies, which covers a reader who has pinned nothing and follows
the OS.

### Classes the renderer writes

Go emits these, so a theme's stylesheet is the only thing that styles them:

- `nav.side`, with `details.side-sec`, `summary.side-summary`, a
  `side-title-link` or `side-title-text`, and `side-chevron`. A section with no
  child pages is emitted as `side-leaf` rather than a `details`, so it carries no
  disclosure triangle.
- `details.side-sub` with `summary.side-subsum`, a nested group for pages that
  share a directory, wrapping a `ul` of the group's pages and of the groups
  below it. The disclosure carries `name="wiki-sub-<parent path>"`, the section
  id at the top level and the parent group's path below it, so each level opens
  one of its groups at a time. The summary carries the row's horizontal padding
  and the link inside it adds none, so a group heading stays aligned with the
  loose pages and leaf groups beside it. A group holding only its `index.md` is
  a plain `li.side-leaf` link instead, the way a section with no child pages is.
- `.active`, on the current page's sidebar link and on the current section's
  title, which is how a theme marks position. The same link carries
  `aria-current="true"`, so a screen reader announces the position the class
  only paints, the way the tag page's current chip already does.
- `.breadcrumb`, `.crumb-sep`, `.crumb-cur`
- `.prose`, `h1.title-long` on a title past 40 characters, `.page-lead`,
  `.page-meta`, `.chip`, `.chip-type`, `.tag-link`, `.source-ref` on a citation
  that resolves to a sources entry, and `.page-download` on the per-page
  Markdown download
- Tag pages: `.kicker`, `.tag-hash`, `.tag-often`, `.tag-all-link`,
  `.tag-controls`, `.seg` with `aria-pressed` buttons, `.tag-check`,
  `.tag-group`, `.tag-row` with `.tag-row-head`, `.tag-badges` and
  `.tag-row-meta`, `.tag-muted`, `.tag-all`, `.tag-all-log` with its
  `.tag-all-label`, and `a.chip[aria-current]` for
  the current tag. The grouping and deprecated toggles, and whole-row
  navigation, are driven by an inline script on `data-tag-list`,
  `data-tag-group`, `data-tag-row`, `data-tag-setmode`, `data-tag-dep` and
  `data-tag-dep-note` hooks, so they work without new assets.
- Content layout: `.toc-aside` with `.toc-aside-title` and `.toc-list`,
  `.toc-btn` with `.toc-panel`, present only on a page with two or more
  level-two headings, and `.prevnext` with `.prevnext-card`,
  `.prevnext-prev`, `.prevnext-next`, `.prevnext-dir` and `.prevnext-title`.
  The header's `{{.TopNav}}` links sit in `.top-nav`, each external one carrying
  `.nav-ext` on its arrow. The drawer repeats them under `.side-links`: the
  in-wiki `{{.TopNavInternal}}` first, then `{{.TopNavExternal}}`, each under a
  `.side-links-title`. The drawer opens with `.drawer-head`, holding the
  `.drawer-close` button first, which opening the drawer focuses, and a
  `.drawer-brand` home link, shown only where the sidebar is a drawer.
- The full width reading mode: the toggle is `.reading-toggle`, an `.icon-btn`
  in the header, hidden at 860px and below where the layout is one column
  anyway, and the script sets `reading-mode` on the `<html>` element, so
  a theme that restyles keeps both. In reading mode the article takes the
  columns the sidebars held, the sidebar becomes a drawer reached from
  `.menu-btn`, the contents column hides behind `.toc-btn`, and the top
  navigation moves into `.side-links`.
- Header tooltips: each icon-only `.icon-btn` in the header carries its label
  in `data-tip`, which the default draws as a pill under the button after a
  300ms hover, or at once on keyboard focus, and never on touch. The controls
  carry no `title`, so two tooltips never stack. The theme and width toggle
  scripts rewrite `data-tip` and `aria-label` together as the state changes:
  Dark theme or Light theme, Full width or Normal width.
- A multi-site group index: `.site-list` with `.site-item`, `.site-link`,
  `.site-name`, `.site-badge`, `.site-badge-wiki` and `.site-desc` for the wikis
  of a group, then `.site-group` with `.site-group-title` and `.folder-list`,
  `.folder-item`, `.folder-link`, `.folder-name`, `.folder-arrow` and
  `.folder-desc` for its folders. The link stretches over the whole card, so a
  tap anywhere opens it while the link text stays the title and badge. Such a
  page has no sidebar, which the layout marks with `.layout.layout-solo`.
- `.toc`, `.heading-anchor`, and `.callout` with
  `.callout-title`, `.callout-icon`, `.callout-body` and the per-kind modifiers
  `callout-note`, `callout-tip`, `callout-important`, `callout-warning`,
  `callout-caution`
- `table` with `thead` and `tbody`, where a header cell is a `th` carrying
  `scope="col"` and any alignment a table declares is a `style` on the cell
- `pre.mermaid`, `pre.code` around an unhighlighted block, and `pre.code.chroma`
  around a Chroma-highlighted one, each with a `language-*` class on the inner
  `code` element

`diagrams.js` adds a `code-copy` button to every `pre` in the prose (code and
  text blocks), top right, carrying `aria-label` and `data-copy` for feedback.

### Classes the clients write

`search.js` builds `search-empty-state`, `search-empty-hint`, `search-quick-links`,
`search-results-list`, `search-result-item` with `selected`, `search-result-top`,
`search-result-section`, `search-result-sep`, `search-result-doc`,
`search-result-date`, `search-result-title`, `search-result-icon`,
`search-result-snippet`, `search-match`, and, when a tree's index carries the
wiki of each hit or a single bundle's hits are both pages and log entries,
`search-result-group` with `search-group-heading` and `search-group-more`. The
template's footer carries `#searchGraph` for opening the selected hit in the
graph; the client leaves it hidden when the result has no graph node.

On a touch device, matched by `(hover: none) and (pointer: coarse)` rather than
by width, the default drops the keyboard hints from the footer and keeps only its
actions as 44px pills, hiding the footer when none is shown. The close button
shows its `.search-close-text` label, "Cancel", in place of the ESC key.

`gallery.js` reads the `wiki-gallery` figure stacks in the prose, builds the staged carousel from them (`wiki-gallery-stage`, `wiki-gallery-caption`, `wiki-gallery-controls`, `wiki-gallery-prev`, `wiki-gallery-dots`, `wiki-gallery-dot`, `wiki-gallery-next` and `wiki-gallery-counter`), and hands the stage to the lightbox. `diagrams.js` wraps each diagram in `mermaid-frame` with a `mermaid-toolbar`
carrying `mermaid-type`, `mermaid-actions`, the card zoom in `mermaid-zoom`,
`mermaid-zoom-out`, `mermaid-zoom-in` and `mermaid-zoom-pct`, and the
`mermaid-copy` and `mermaid-expand` buttons. It adds `mermaid-rendered` and
builds the lightbox out of `wiki-lbx` with its `wiki-lbx-bar`, `wiki-lbx-id`,
`wiki-lbx-pill`, `wiki-lbx-title`, `wiki-lbx-ctrls`, `wiki-lbx-btn`,
`wiki-lbx-stage`, `wiki-lbx-content` and `wiki-lbx-hint`. The same viewer opens on a
content image clicked inside `.prose`; then `wiki-lbx-pill` reads Image
and the title is the image's alt. A gallery opens the same viewer with a
bottom rail (`wiki-lbx-rail`, `wiki-lbx-dots`, `wiki-lbx-dot`, `wiki-lbx-counter`)
carrying prev, one dot per image and a counter, instead of the hint, and the
same keys move between images. A diagram that will
not parse keeps `mermaid-fallback` on the source element and gains a
`mermaid-error` card with `mermaid-error-head`, `mermaid-error-detail` and
`mermaid-error-source`.

A theme that replaces `template.html` must load `charts.js` the way the
default does, `{{if .HasCharts}}<script src="{{.Base}}charts.js?v={{.AssetVersion}}" defer></script>{{end}}`,
or each chart stays an empty reserved box above its data table.

A theme that replaces `template.html` must load `gallery.js` the way the
default does, `{{if .HasGalleries}}<script src="{{.Base}}gallery.js?v={{.AssetVersion}}" defer></script>{{end}}`,
or a page with a gallery renders the readable stack with no carousel.

`charts.js` draws into the `chart-view` of each `figure.chart`, reading the
spec from its `chart-spec` script, and marks the view `is-drawn` and the figure
`data-drawn` when it is done. A spec Vega rejects becomes a `chart-error` note
in the view, and the figure's `chart-data` disclosure opens. The caption is
`chart-caption`. Vega's tooltip is `#vg-tooltip-element`.

`search.js` adds `search-status`, and wraps the rows it writes in a plain
`div` inside `#searchResults`.

An unstyled class is invisible rather than broken, so a theme that misses one of
these loses the affordance, not the feature. The ids above are the ones that
break behaviour.

## Building a theme

Three sizes, cheapest first. All three are one directory.

**Recolour.** Copy the default's `tokens.css` into `assets/`, change the values
you care about, and declare one asset. Fonts, template and all three clients are
inherited. This is the right answer nine times out of ten.

**Reskin.** The same, plus `wiki.css` and a `fonts/` subtree, and optionally
`brand-mark.svg` and `favicon.svg`. You keep the default's `template.html`,
`search.js` and `graph.js`, so the DOM contract above stays satisfied for free.
The template's heading permalink lands on every level below the page title, so
a reskin's `wiki.css` has to style `.heading-anchor` at every level rather than
on the level-two headings alone.

**Relayout.** Replace `template.html` as well, or use slots to inject into the
default's shell without owning it. Read the DOM contract section first; this is
the only tier where you can break the clients.

A checklist before shipping one:

- Render it and open a page. The `theme.json` in the output records the resolved
  theme, which is the quickest way to confirm the override was picked up at all.
- Open the search modal and type. That exercises the index fetch, the base path
  and the result styling in one go.
- Click a diagram, open the lightbox, and pan it.
- Open the [Charts test bed](../testbed/charts.md) and toggle the theme. Every
  series, axis and label should change ground with the page.
- Check both grounds. A theme that declares only light values inherits the
  default's dark ones, which is usually fine and occasionally wrong.
- Tab through the page. The focus ring is a 2px outline at a 2px offset, so a
  stray `outline: none` anywhere is a bug.
- Check 320px. Overflow at that width is easy to miss, and was a real failure in
  the design the default theme is drawn from.
- Confirm the focus ring, and any control whose only boundary is a border, clear
  3:1 against the surface they sit on.

## Recolouring without restating anything

Because a theme inherits, a recolour is one file. Copy the default's `tokens.css`
into `assets/`, change the values you care about, and declare nothing else:

```json
{ "name": "acme", "assets": { "tokens.css": { "mode": "replace" } } }
```

Everything else, including the fonts, the template and all three clients, is inherited
byte for byte. This is the case the manifest's `inherit` mode exists for, and it
is why an override does not have to be a fork.

## The base path

`--base` moves the site. It is both the URL prefix and the path inside the output
directory, so a rendered directory can be dropped behind any static file server
unchanged: the pages are already where the links say they are. With
`--base /docs/deep/`, `--out out`, the pages are written under `out/docs/deep/`
and every asset, page link, the search index fetch, the mermaid bundle path and
the root redirect follow.

A page names the search index twice: `{{.Base}}` is where its own assets and
links live, and `{{.SearchBase}}` is where the index it fetches lives. The two
are equal for a single bundle, and `SearchBase` is the tree base for a wiki of a
multi-site tree, where one aggregate index spans every wiki. The client reads
them as `window.__WIKI_BASE` and `window.__WIKI_SEARCH`.

A page carries a third base for its brand anchor, `{{.HomeHref}}`. It is
`{{.Base}}` for a single bundle and the tree base for a wiki or group of a
multi-site tree, so the mark and the wordmark always mean the deployment home.
The default template links the brand to it while every asset and preload still
hangs off `{{.Base}}`. A theme that writes `{{.Base}}` for the brand keeps a
single bundle unchanged but sends a tree reader to the local wiki's home.

The graph view has its own pair. `{{.GraphHref}}` is the page every header links
to, and `{{.GraphBase}}` is where that page fetches its catalogue. Both are the
tree base for a wiki or group of a multi-site tree, where one view and one
aggregate span every wiki, and `{{.Base}}` for a single bundle.
`{{.GraphPage}}` is true on the view itself, so a theme can widen the column and
mark the header control current; the default's template does both.

An offline render changes the base pair rather than adding a third one.
`{{.Base}}` is relative to `{{.DocBase}}`, the path from the page to the render
root that the template writes into `<base>`. `{{.PageHref}}` is the page's own
path under that root, for in-document links; an inline theme script that builds
a fragment must use it. The renderer rewrites fragment-only `<a>` links in the
finished page.

The breadcrumb keeps the same markup in both cases, and only a tree adds a
prefix. A single bundle reads `Docs / section / page`. A tree page reads
`tree-title / folder / ... / wiki-title / section / page`, where the folder
crumbs link to the group indexes and the wiki title links to the wiki home; the
current page is always the last crumb. A group index ends at the group name,
and the tree root ends at the tree title alone. A tag page keeps the trail of
its wiki and then reads `Tags / #tag`, since it is a page of that wiki; a
single-bundle tag page is still `Docs / Tags / #tag`. A section without an
`index.md` is a plain `span` in both trails, as it already is in the rail. Every
segment uses `.crumb-sep` and `.crumb-cur`, so a theme that styles the
single-bundle breadcrumb styles the tree one too. When a trail is wider than
the bar, the default shortens `.crumb-cur` with an ellipsis and keeps the links
before it whole.

## Provenance

Every render writes a resolved `theme.json` next to the pages, recording the
theme's name, version and description, whether an override was applied, the
resolved asset list, the base, and the slot sizes. A published site is
self-describing, and a reader can tell which layer produced it.

## See also

- [`design/branding.md`](../design/branding.md): what a theme owns
- [`usage/container.md`](../usage/container.md): mounting a theme read-only
