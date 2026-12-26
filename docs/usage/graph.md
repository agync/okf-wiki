---
type: Guide
title: Graph view
description: Opening the structural graph in the browser, filtering it, downloading it, and embedding it in the page.
tags: [usage, graph]
---

# Graph view

The graph control in the header opens the structural graph at
`<base>graph.html`. A single bundle writes one page at its base. A multi-site
tree writes one at the tree base, and every wiki's header points there, so the
view spans the tree the way search does. Opening it fetches `graph.json`; no
other page loads the catalogue, and `--graph-inline` removes even that request.

In a tree of more than one wiki the first screen is a map of the wikis: one
node per wiki, sized by its page count and grouped by its top-level directory.
Select a wiki to open its pages; the Wiki control returns to the map or moves to
another wiki. A tree with one wiki opens its pages directly. A cross-wiki link
is an edge between the two wikis on the map. Inside a wiki the drawing has one
node per page and per tag. A page linked from the bundle but missing from it
appears as a dashed node, so a broken link is visible here as well as in the
file. Edges are solid for Markdown links and dashed for frontmatter tags. The
catalogue also carries previous and next page-order edges; the drawing keeps
those out of the canvas and uses links and tags only. At overview scale a
section view draws one edge between two sections, weighted by the links across
them; individual links appear as you zoom in or select a node. In a tree, a
relative Markdown link that climbs out of one wiki and lands on a page in
another becomes a cross-wiki edge in the aggregate; both ends keep their
namespaced IDs, and the edge is drawn in the accent colour and labelled
`cross-wiki` in the list.

A wiki's header control opens the graph already scoped to that wiki, for
example `graph.html?site=projects%2Froundhouse`. The tree index and a group
index open the wiki map. The Wiki control switches between the two.

## Reading it

On a desktop the controls take one row above the drawing: Filter, then Wiki,
Type, Show and Tags, a **Display** menu holding Sections, Tag hubs, Labels and Color by trust,
Path between pages, and an **Export** menu at the far right. **Fit** sits on
the drawing itself, in its top-right corner. At 720px and narrower the row is
Filter and a **Filters** button, which opens the rest as a two-column panel, so
the map starts on the first screen; the status line moves under the map. The
Display and Export menus close on a click outside them or on Escape.

- **Wiki** scopes the view to one wiki. **All wikis** opens the wiki map: one
  node per wiki, sized by its page count and grouped by its top-level
  directory. A tree with only one wiki opens its pages directly. The list groups
  the map by directory and a scoped wiki by section, and the wiki heading names
  the page count. A scope change rebuilds the drawing, so only the selected wiki
  is laid out.
- **Type** narrows by frontmatter type. When the catalogue has `type: Log Entry`
  pages and at least one other type, the view opens on **Content pages (no
  logs)**, because a log archive is chronological rather than linked. Tag hubs
  that tag only log entries drop out with them. The status line reports how
  many log entries are hidden, followed by a **Show N log entries** pill that
  switches Type to **All types**; once they are shown the pill reads **Hide
  log entries** and switches back. Choosing **Log Entry** or **All types**
  directly, or opening `graph.html?type=all`, works too. With pages of two or
  more types the Type control lists them; with one type it stays hidden. The
  Type and page controls are hidden on the wiki map, where they do not apply.
- **Filter** narrows by title, section, type, tag, wiki, or node ID. Matching
  nodes stay lit and the rest fade. The line under the controls reports how many
  nodes are visible, and names the fraction only when a filter, tag, or focus
  narrows the view. Counts are grouped, so a large catalogue reads as
  `2,035 nodes`.
- **Show** switches between all nodes, pages, tags, and missing pages.
- **Sections** groups pages by their top-level section in a labelled grid. The
  section is the directory title, or a title set with `--sections`; there is no
  `section` frontmatter field. Tag hubs and missing pages get their own cells.
  A cell gets room in proportion to the pages it holds, so a log archive no
  longer takes the same space as a two-page section. Changing it clears the
  current focus and relayouts. A section name wider than its cell is shortened
  at a word boundary with an ellipsis rather than squeezed, so the letters keep
  their shape at every zoom.
- **Tag hubs** shows or hides tag nodes and tag edges. A catalogue with more
  than 500 nodes opens with them collapsed. Hiding them leaves the Tags filter
  and page tags in place; Show Tags is disabled while the hubs are collapsed.
  Changing it also clears the focus and relayouts.
- **Tags** opens a checkbox list of the bundle's tags, most used first. A page
  has to carry every selected tag; selected tag hubs stay visible. The count
  beside each tag is the number of pages that carry it. A search field filters
  the list, and tags used by one page stay behind **One-off tags**. A tag named
  in the URL but absent from the graph still appears in the list, marked as
  missing, so it can be removed.
- Without Sections, a dense catalogue opens on a readable patch around a page
  with a typical number of connections. With Sections on, it opens on the
  section grid. **Fit** draws the catalogue as a map, trimming the
  outermost percentile so one stranded page cannot shrink it.
- **Labels** hides or shows the names. At most 50 names are drawn in one view,
  and one is chosen only where it fits without covering another name or another
  node. When the view is zoomed out, only hubs are named: tag hubs and the
  busiest quarter of the connected pages. Ordinary page names join as you zoom
  in, or as soon as a filter or focus asks for them. A small graph that already
  fits at a readable scale can show page names immediately. Names keep their
  screen size at every zoom. Hover a node or select it to reveal its own name.
- **Color by trust** colours page nodes by `human-reviewed`,
  `machine-confirmed`, `unverified`, or `stale`/`drifted` (URL `?color=trust`)
  and outlines drafts with a dashed stroke.
- **Long titles**. A title can be longer than a name, because a log entry or a
  generated page may carry its summary there. The view draws the catalogue's
  `label`, which the render keeps to about 64 characters from the first
  sentence or clause, so a node stays a name on the canvas, in the list, in the
  details heading, in the status line, in a connection button, and in the path
  picker. The full title stays on hover, under **Full title** in the details
  panel, and on the page itself. A render warns on stderr when a title is
  longer than 80 characters or carries a line break; the fix belongs in the
  bundle, where shortening the title and moving the summary into `description`
  keeps the sidebar, the tab title, and search results readable too.
- **Path between pages** opens a From and To picker. **Find path** highlights the
  shortest undirected link path between the two pages and fades everything else.
  **Clear path** returns to the unfiltered view. The path is a local view state,
  not a URL parameter.
- Select a node for its kind, section, tags, and incoming and outgoing link
  counts. The rest of the drawing fades to that node's neighbourhood: two hops
  for a page (one when that set is very large), one for a tag. When the
  neighbourhood fits, the view frames it.
- The panel lists the node's connections as buttons, one per neighbour, forty
  at a time with the rest behind one more click. A page that contributes more
  than one link edge says how many, so the link totals and the button list
  agree. The catalogue records one link edge per anchor in the source page, so
  two links under one heading count once there while the Connections panel
  counts every distinct link. Select one to move to that node, or use **Open
  page**, **Open tag page**, or **Clear selection**. Escape also clears the
  focus. With the keyboard, tab to the graph, use the arrow keys to move between
  nodes, and press Enter for the details.
- Drag a node to move it. Scroll to zoom, drag the background to pan, and
  select **Fit** or double-click the background to fit the graph again. On a
  touch screen, pinch to zoom and drag to pan; the status line gives the hint
  that matches the device.
  An edge whose endpoints are both outside the view is not drawn, and an
  overview zoom hides edges unless a node is selected.
- **Export** holds **Download JSON**, which saves the same bytes the view
  loaded as `graph.json`, and **Open raw JSON**, which opens the file itself.

The force layout seeds its random tie-breaks from the visible catalogue. The
same catalogue and view settings produce the same node positions on every
visit in the same client; positions are computed in the browser and are not
stored in `graph.json`. The section grid is fixed by construction.

The page carries no page text and no embeddings. It is the structural layer,
and the search catalogue remains the place for text. Sections and Tag hubs are
view settings; they are not part of the shared URL state.

## List view

At wide widths a **List view** sits beside the drawing. At narrow widths it
follows the drawing instead. It lists the nodes and edges that match the
current Filter, Wiki, Type, Show, Tags, Sections and focus, with incoming and
outgoing link counts on each node, and the link text and heading anchor on link
edges. The wiki map groups wikis under their top-level directory. Inside a
wiki the nodes are grouped under their section. The counts in the status line
stay in step with the drawing.

The first page shows every wiki rather than the first two hundred rows of an
alphabetical list: the per-wiki cap spreads the rows across the tree, and a
scoped wiki spends the whole page on itself. **Show all** still expands the
whole list. On a narrow screen the list is the reliable path: the map keeps its
shape and the names that fit, and the list below names every wiki.

Select a node in the list to select it in the drawing, open its details and
focus its neighbourhood. The list marks the current node. Node rows are normal
buttons; the node list is one tab stop, and the arrow keys move between rows.
The structure can therefore be read and navigated without the SVG.

A large catalogue shows a first page of rows with a **Show all** button in each
section. The status line gives the full counts. The list follows the URL state;
it does not add another parameter.

## From search

Search results carry an **Open in graph** action when the hit has a graph node.
It opens the graph focused on that page with the query still active, so the
focused neighbourhood and every other matching node stay lit while the rest
fades. The action is hidden for tag-search rows, which do not name a page node.

## Shareable view state

The graph writes its view state into the URL. Focus, depth, Show, Filter, Wiki,
Type and Tags share one link, for example
`graph.html?site=projects%2Froundhouse&focus=projects%2Froundhouse%3Apage%3Aindex&depth=1&kind=page&q=graph`.
Defaults are omitted, so a plain `graph.html` stays plain and opens the wiki
map. Repeated `tag` parameters narrow to pages carrying every named tag. In a
tree a node ID carries its wiki key, so a focus names the full aggregate ID.
`site` names one wiki of a tree; `type` names a page type, `content` for
everything except `Log Entry` pages, or `all`. A `focus` link without `site`
opens the wiki that owns the focused node, so a page's Connections panel still
lands on its local graph. A focus that names a page the default type would hide,
such as a log entry, widens the type scope rather than answering "not found".
While the map is showing, only `q` travels in the URL; page filters belong to a
wiki.

Back and forward restore the controls, the tag checks and the focus state.
Pan and zoom are not in the URL. Changing Wiki, Type, Show, Tags or focus adds a
history entry. The toolbar's Show all also adds one; the list's Show all only
expands rows. Typing in Filter replaces the current entry so a long query does
not create one entry per keystroke; back and forward move between the discrete
states around it. The tag search and the one-off toggle are view settings, not
URL state.

## Local graph and backlinks

Every content page has a **Connections** panel near the foot. It lists the
pages that link to the current one, once per page, on two lines. The first
names the source page, with the section it belongs to on the right unless the
section repeats the title. The second names the heading the links sit under and
quotes the text of every link that page makes to this one. A page that links
from more than one place carries a count of its links there instead, with the
number of places when the two differ, and one nested row per place. A nested
row names the heading its links sit under, or **Top of page** above the first
heading, and opens the source there. Links under one heading
share a row. Pages follow the sidebar's section order, then title, and links
follow document order. A page with no incoming links gets one short line in
place of the panel, "No other page links here yet.", with the Local graph link
beside it, which is useful for finding orphans. A log entry with no incoming
links has no Connections section at all, since its Older and Newer cards are
how a reader moves on. The panel is static HTML; it works with JavaScript off.

The same panel has a **Local graph** link. It opens the graph focused on the
current page and its direct neighbours. The URL names the node and depth, for
example `graph.html?focus=page:usage/graph&depth=1`. The focus node is selected
and its neighbourhood is lit while the rest of the graph fades. **Show all**
clears the focus, fits the graph and keeps the current filters.

Backlinks are collected within one wiki. Cross-wiki links appear as edges in
the tree's aggregate graph, not in a wiki's Connections panel. The
[graph evolution](../design/graph-evolution.md) page records the distinction.

## Embedding the catalogue

```bash
okf-wiki render --content ./docs --out ./public --graph-inline
```

`--graph-inline` writes the catalogue into the page instead of leaving the
client to fetch it. The page is larger, and opening the view makes no second
request. That helps when a viewer or proxy blocks `fetch` of a sibling file.
The rest of the site still resolves through `--base`, so a local preview is
served rather than opened from disk; `okf-wiki serve` is the short path. An
offline render (`--offline`) inlines the catalogue automatically.

The environment equivalent is `OKF_WIKI_GRAPH_INLINE=true`.

## The reserved path

The view needs `graph.html` at the render root. A Markdown page `graph.md` at
that root would render to the same path, and so would a static file called
`graph.html`, so either one fails the render with the path named rather than
being overwritten. Rename the page or the file.

In a multi-site tree only the root is reserved. A `graph.md` inside a wiki
below the root is an ordinary page of that wiki, because the tree's view is at
the tree base.

## See also

- [Graph catalogue](../reference/graph.md): the schema, node and edge fields,
  and how the file is built.
- [Graph evolution](../design/graph-evolution.md): the roadmap and guardrails.
- [Multi-site trees](multi-site.md#the-graph-catalogue): the aggregate in a
  tree.
