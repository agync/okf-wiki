---
type: Reference
title: Agent access
description: The llms.txt discovery file and pages.json manifest that let an agent choose a page before fetching its Markdown source.
tags: [reference, agents, metadata]
---

# Agent access

For a quick start, local and remote MCP configuration, federation examples and troubleshooting, see the [MCP server guide](../usage/mcp.md). The [agent access guide](../usage/agent-access.md) covers the discovery files and citation fields.

Every render writes two small discovery files beside the search and graph
catalogues: `llms.txt` and `pages.json`. They describe the content pages and
point at the Markdown source that is already copied beside each page. Neither
file contains page text, so an agent can choose what to read before paying for
the content.

Every wiki writes the pair at its own base, so a client can be pointed at one
wiki of a tree. A tree also writes an aggregate `pages.json` at its base, and an
`llms.txt` that routes to each wiki's own file. A root wiki writes its pair at
the tree base, where it covers everything under it.

## HTML and HTTP discovery

Every rendered page carries standard `<link>` elements in its `<head>` so an
agent handed a single page URL can switch to its Markdown source or locate the
wiki's discovery files without scraping navigation:

```html
<link rel="alternate" type="text/markdown" href="/wiki/usage/cli.md">
<link rel="describedby" type="text/plain" href="/wiki/llms.txt" title="LLM index">
<link rel="describedby" type="application/json" href="/wiki/pages.json" title="Page manifest">
<link rel="mcp" href="/wiki/_/mcp">
```

- `rel="alternate"` (`type="text/markdown"`) appears only on content pages,
  never on synthetic pages such as `graph.html`, tag listings or group indexes.
- `rel="describedby"` points at the owning wiki's `llms.txt` and `pages.json`.
  Group indexes and the tree's `graph.html` point at the tree root's pair.
- `rel="mcp"` is emitted only when `--mcp-url` is set or `okf-wiki serve --mcp`
  is active, and never in offline renders.

`okf-wiki serve` sends matching RFC 8288 `Link` headers on `GET` and `HEAD`
responses for rendered HTML pages inside `--base`, letting a client discover
the Markdown source, nearest governing `llms.txt` and `pages.json`, and any
active MCP endpoint before reading the body. Non-HTML assets, redirects, 404s
and the root redirect outside `--base` receive no `Link` header. Non-ASCII
paths are percent-encoded.

## llms.txt

`llms.txt` is a Markdown discovery document. It starts with the wiki title and
description from the bundle-root metadata, brief operational guidance, the
published agent interfaces, and then groups one line per page by section:

```markdown
# Wiki

> Docs for the example service.

Fetch the Markdown (.md) links below instead of HTML pages. Use [pages.json](pages.json) to filter pages, resolve heading anchors (`url#anchor`), and check `contentHash` before re-reading.

- [pages.json](pages.json): Page manifest with IDs, tags, status, trust, sources, headings, and content hashes.
- [graph.json](graph.json): Structural graph of links, tags, frontmatter path edges, and page order.
- [changes.json](changes.json): Pages added, changed, or removed in the latest render.
- [health.json](health.json): Broken links, orphans, tag-only pages, cycles, stale pages, and hubs.

## Usage

- [Command line](/wiki/usage/cli.md): Running the binary, with render and serve.
- [Configuration](/wiki/usage/configuration.md): Every flag and its default.
```

When `--bundle` is enabled, a wiki's `llms.txt` also lists `okf-bundle.zip`.
When MCP is active under `serve --mcp` or configured with `--mcp-url`, the
preamble leads with the endpoint and its core read-only tools (`context_for`,
`search_wiki`, `read_section`, `read_page`, `neighbors`, `path`,
`suggest_pages`, `changes` and `health`), and adds an `MCP endpoint` bullet.
Static renders omit MCP unless `--mcp-url` is set. Offline renders always omit
MCP and reject `--mcp-url`.

Each page link points at the page's Markdown source, not its HTML. The
description comes from the page's frontmatter and is omitted when empty.

In a tree, each wiki gets this file at its own base, listing only that wiki's
pages. The tree base holds a router instead of every page, so an agent reads the
page list of the one wiki it needs:

```markdown
# Wiki

> Wikis published here.

Start with one wiki's `llms.txt` below rather than the aggregate manifest unless filtering across every wiki. Fetch each page's `.md` link instead of HTML, and use `pages.json` for IDs, tags, trust, sources, heading anchors (`url#anchor`), and `contentHash` caching.

- [pages.json](pages.json): Aggregate page manifest across every wiki (namespaced IDs).
- [graph.json](graph.json): Aggregate structural graph across every wiki, including cross-wiki links.
- [changes.json](changes.json): Aggregate pages added, changed, or removed in the latest render.
- [health.json](health.json): Aggregate structural health, including broken cross-wiki links.

## Wikis

- [Alpha](alpha/llms.txt): The alpha wiki. (27 pages)
- [Beta](beta/llms.txt): The beta wiki. (12 pages)
```

The router names each wiki's page count so a client can see the size of a wiki
before fetching it, and omits `okf-bundle.zip` because archives live per wiki.
The tree-base `pages.json` stays the whole table, for a client that wants to
filter across every wiki.

## pages.json

`pages.json` is the machine-readable page table. It has a schema version, the
render date, and one entry per content page. Each wiki of a tree writes its own
table with plain page IDs, and the aggregate at the tree base holds all of them:

```json
{
  "version": 1,
  "okfVersion": "0.3",
  "title": "Example docs",
  "description": "Documentation for the example service.",
  "license": "MIT",
  "generatedAt": "2026-10-23",
  "interfaces": {
    "llms": "/wiki/llms.txt",
    "graph": "/wiki/graph.json",
    "searchIndex": "/wiki/search-index.json",
    "searchContent": "/wiki/search-content.json",
    "changes": "/wiki/changes.json",
    "health": "/wiki/health.json",
    "bundle": "/wiki/okf-bundle.zip",
    "mcp": "/wiki/_/mcp"
  },
  "pages": [
    {
      "id": "page:usage/cli",
      "title": "Command line",
      "description": "Running the binary, with render and serve.",
      "url": "/wiki/usage/cli.html",
      "markdownUrl": "/wiki/usage/cli.md",
      "section": "Usage",
      "tags": ["usage", "cli"],
      "status": "stable",
      "generatedAt": "2026-10-20T09:00:00Z",
      "generatedBy": "human:jane",
      "trust": "human-reviewed",
      "verified": [
        {"by": "human:jane", "at": "2026-10-21T09:00:00Z"}
      ],
      "sources": [
        {
          "id": "cli-ref",
          "resource": "https://example.com/cli",
          "title": "CLI reference"
        }
      ],
      "contentHash": "…",
      "headings": [
        {"id": "live-reload", "title": "Live reload"}
      ]
    }
  ]
}
```

| Field | Meaning |
| :--- | :--- |
| `id` | The graph page node ID. An aggregate prefixes it with the wiki's path. |
| `title` | The page title. |
| `description` | The frontmatter description, when present. |
| `url` | The rendered HTML page. |
| `markdownUrl` | The Markdown source beside it. |
| `section` | The section title. |
| `site`, `siteKey` | The wiki title and path, only in a tree aggregate. |
| `type`, `status` | Frontmatter values, when present. |
| `resource`, `supersededBy` | Frontmatter path fields, when present. |
| `tags` | The page's frontmatter tags. |
| `generatedAt`, `generatedBy`, `staleAfter` | Frontmatter dates and generator, when present. |
| `trust` | Current trust tier: `unverified`, `machine-confirmed` or `human-reviewed`. |
| `verified` | Verification events, when present. |
| `sources` | The `sources` list, when present. |
| `contract` | Attested Computation contract, when present: `runtime`, `parameters`, `computation`, `executor` and `attester`. |
| `contentHash` | SHA-256 of the page's Markdown source, including frontmatter. |
| `headings` | Heading anchors and titles, in document order. |

The manifest top level also carries the bundle-root metadata when declared:
`okfVersion`, `title`, `description` and `license`, plus an optional
`interfaces` object locating the sibling discovery files and endpoints:
`llms`, `graph`, `searchIndex`, `searchContent`, `changes`, `health`,
`bundle` (only on wikis rendered with `--bundle`, never on a tree aggregate),
and `mcp` (only when `--mcp-url` is set or `serve --mcp` is active, never
offline). For a tree aggregate, the title and description come from the tree's
own metadata and the per-wiki entries keep their own page fields.

The `headings` list uses the same anchors as the rendered page, so an agent can
cite `url#anchor` or fetch the Markdown and find the section by its heading.
`contentHash` changes when the source changes, which lets a cache decide whether
to re-read a page without comparing the whole text.

## Token use

A manifest entry is a few hundred bytes, so a wiki's manifest stays far smaller
than the pages it describes: the current documentation manifest is a few tens of
kilobytes. An agent should read the `llms.txt` or `pages.json` of the wiki it
needs, choose one page, and fetch that page's Markdown source. It should not
fetch the HTML for discovery. In a tree, start at the router and then at that
one wiki's files: the aggregate `pages.json` is every page at once and is rarely
the right first fetch.

## Search from a terminal

Search reads the rendered catalogue, not the source bundle, so render once and
then query as often as needed:

```bash
okf-wiki search "cross-wiki" --out ./public --base /wiki/ --json --limit 5
```

`--site`, `--tag` and `--section` narrow the result. `--limit` is 1 through 20
and defaults to 5. The JSON response is the same shape the MCP tool returns:

```json
{
  "query": "cross-wiki",
  "total": 6,
  "results": [
    {
      "pageId": "page:usage/graph",
      "title": "Graph view",
      "pageTitle": "Graph view",
      "section": "Usage",
      "url": "/wiki/usage/graph.html",
      "markdownUrl": "/wiki/usage/graph.md",
      "tags": ["usage", "graph"],
      "snippet": "… a cross-wiki edge in the aggregate …",
      "score": 44,
      "contentHash": "…"
    }
  ]
}
```

`total` is the number of matches after filters, before `--limit`. `snippet` is
an extractive window around the first matching term. `pageId`, `anchor`,
`markdownUrl` and `contentHash` are the citation fields. The CLI and MCP share
one result order. They use the same field weights and tie breaks as the browser
search for a flat result list; the browser additionally groups a tree's results
by wiki and applies its own per-site caps.

## MCP search and reading

`okf-wiki mcp` serves search and reading as a read-only Model Context Protocol
stdio server:

```json
{
  "mcpServers": {
    "okf-wiki": {
      "command": "okf-wiki",
      "args": ["mcp", "--out", "/srv/wiki/public", "--base", "/wiki/"]
    }
  }
}
```

The server exposes twelve read-only tools:

| Tool | Arguments | Returns |
| :--- | :--- | :--- |
| `list_sources` | none | Configured wikis, their base URLs and render IDs. |
| `search_wiki` | `query`, `sources`, `limit`, `site`, `tag`, `section` | Ranked snippets with citations. |
| `suggest_pages` | `text`, `sources`, `limit`, `minScore` | Subjects a draft should update, or `new_subject`, with the pages to read first. |
| `rules_for` | `path`, `pageType`, `tags`, `task`, `sources`, `includeDraft` | Verbatim rule, invariant, guidance, and decision pages matching the context. |
| `read_page` | `source`, `pageId`, `maxTokens` | The page's Markdown source, capped at the budget, with trust/status warnings. |
| `read_section` | `source`, `pageId`, `anchor`, `maxTokens` | One heading-anchored section as plain text, with trust/status warnings. |
| `context_for` | `query`, `sources`, `maxTokens`, `limit`, `minTrust`, filters | The best sections that fit the budget, with epistemic warnings and a `receipt`. |
| `neighbors` | `source`, `pageId`, `depth`, `kinds` | The local graph with typed edges. |
| `path` | `source`, `from`, `to`, `maxDepth`, `kinds` | The shortest undirected path and its edges. |
| `changes` | `source` | Pages added, changed or removed in the latest render. |
| `health` | `source` | Broken links, orphans, tag-only pages, cycles, stale pages, drifted pages, page findings and most connected pages. |
| `digest` | `source`, `days` | Attention queue, trust coverage, open drafts, drifted/stale pages, decisions, and recent changes. |

`read_page` defaults to 4,000 tokens, `read_section` to 2,000 and `context_for`
to 3,000. The limit is an estimate of four bytes per token, not a model
tokenizer. Each result carries `estimatedTokens` and `truncated` so an agent
knows when to ask for a smaller section or a larger budget.

`context_for` is the usual first call for a task. It runs the ranked search,
selects the matching sections rather than whole pages, and truncates the last
section that would cross the budget. It accepts `minTrust` (`unverified`,
`machine-confirmed`, or `human-reviewed`) and returns a `receipt` recording
`budgetTokens`, `usedTokens`, `sectionsReturned`, `sectionsDropped`,
`clippedSections`, and epistemic `warnings` (such as stale, draft, deprecated,
or unverified pages). The text is extractive; no summary is generated.

`rules.json` indexes pages typed `Rule`, `Invariant`, `Guidance`, or `Decision`
(or any page declaring `applies_to` or `x-applies-to` globs) with their verbatim
Markdown body. `rules_for` and `okf-wiki rules` deliver matching rules without
summarizing them, skip `deprecated` entries, and exclude `draft` entries unless
`includeDraft` is set.

Pass `--access-log PATH` (or `OKF_WIKI_ACCESS_LOG`) to `okf-wiki mcp` or
`okf-wiki serve --mcp` to append one compact JSONL receipt line per
`context_for`, `read_page`, `read_section`, and `rules_for` call.

`neighbors` accepts `link`, `tag`, `path`, `previous` and `next` in `kinds`.
Path edges come from frontmatter path fields that resolve to a concept, and
carry the field name in `field`. Previous and next are stored in `graph.json`
from the page order inside each site and section; the agent reader also derives
them from `pages.json` for older catalogues. `path` uses the same undirected
graph, so it can follow links, tags, path fields or page order. A path result
includes the edge that connects each pair.

`changes` reads `changes.json`, which compares the current `pages.json` with the
previous render in the output directory. It reports `added`, `changed` and
`removed` pages with the current and previous content hashes. Only the latest
render is stored; a first render reports every page as `added`. `health` reads
`health.json`, which reports broken links, orphans, tag-only pages, link cycles,
stale pages and the ten most connected pages. Index pages are not orphans.
Stale dates accept an RFC 3339 date-time with an offset or a date only, like the
tag badge; a malformed `stale_after` is never treated as fresh.

`search_wiki` works without `pages.json`, with the Markdown URL derived from the
HTML URL. Page IDs, `read_page`, `read_section`, the tag filter and the site
filter need `pages.json`. `neighbors` and `path` work from `graph.json`;
new catalogues store previous and next there, while an older catalogue without
them uses `pages.json`. `read_page` also needs `--base` when
the render uses absolute URLs, so the server can resolve a Markdown URL back to
the site directory. The server reloads the rendered files before each tool call,
so a re-render is visible without restarting the MCP process. If `changes.json`
or `health.json` is absent or unreadable, only those two tools fail; search and
reads still work.

## Federating sources

`okf-wiki mcp` is a standalone process. It can read the local output with
`--out`, or one or more published wikis by base URL:

```bash
okf-wiki mcp \
  --source docs=https://docs.example.com/wiki/ \
  --source ops=http://ops.internal/wiki/ \
  --source-token docs=DOCS_BEARER_TOKEN
```

`--source` is repeatable. `--source-token NAME=ENV` adds a bearer header for
that source only. HTTPS is recommended but not required: HTTP is useful behind
a tailnet or an authenticated proxy. A bearer token sent over plain HTTP
prints a warning.

When more than one source is configured, page IDs are namespaced as
`<source>:<id>`, and search results carry a `source` field. Pass `source` to
the page, graph, change and health tools and `sources` to search and
`context_for`. `neighbors` and `path` stay inside one source. A tree can be one
source at its base, which is the aggregate, or one source per wiki at that
wiki's base; the aggregate is not split automatically.

Remote sources are refreshed at most every 30 seconds. Local `--out` sources
reload before each tool call. A source that fails to load stops startup with
its name and error, rather than serving a partial federation silently.
`list_sources` names the configured bases. A source URL may be mounted under a
different path from the render base; the search index carries the render base,
so citations still point at the published files. Multi-source search reports a
per-source failure in `errors` and returns the healthy results.

For upstream OAuth, put a client-credentials proxy or gateway in front of the
source and let it inject the `Authorization` header. A browser-cookie OAuth
flow is not suitable for headless MCP fetches. The MCP endpoint itself has no
mandatory auth: public deployments can run behind a rate-limiting proxy, and
private deployments use their existing proxy, Tailscale or OIDC boundary.

`okf-wiki mcp --http 127.0.0.1:8090` serves the same JSON-RPC handler at
`/mcp`. TLS and authentication belong at the edge. The HTTP listener is
stateless apart from the source cache.

`okf-wiki serve --mcp` mounts the same handler on the wiki's listener under the
render base, at `<base>/_/mcp`, so one process and one port publish the pages
and the agent surface. The mounted endpoint reads the local render and reloads
before each tool call. `--mcp-prefix ""` mounts it at `<base>/mcp` instead. Both
HTTP shapes are read-only and unauthenticated.

A local source's `url` and `markdownUrl` are absolute when `--public-url` is
set, or under `serve --mcp --trust-forwarded` when the request carries a valid
forwarded host and scheme. Otherwise they are paths, and `search_wiki`,
`context_for`, `suggest_pages`, `neighbors` and `path` add `urlNote`, a sentence saying the server
knows no host and that `read_page` and `read_section` read a result by its
`pageId`. See [Result links](../usage/mcp.md#result-links).

## Multi-site and offline

In a tree each wiki has its own `pages.json` with plain IDs such as
`page:index`, and its own `llms.txt`, `changes.json` and `health.json`. The
aggregate `pages.json` at the tree base has namespaced IDs such as
`alpha:page:index` and carries `site` and `siteKey`. These agent files follow
the render's URL mode: absolute paths online, and paths relative to the file
that carries them for an offline folder, so a wiki's own pair resolves against
that wiki's directory. The per-wiki search and graph catalogues stay relative to
the render root, because the browser fetches them from there.

The generated files reserve `llms.txt`, `pages.json`, `changes.json`,
`health.json`, `rules.json`, `digest.json` and `digest.html` at every wiki's base. With `--bundle`, every wiki also reserves
`okf-bundle.zip` at its own base. A bundle that already contains one of those
names fails the render and names the collision rather than overwriting the
reader's file.

`llms.txt` and `pages.json` are discovery metadata. `changes.json` and
`health.json` are render state, not a second content store. The search
catalogue remains the place for ranking, and the graph catalogue remains the
place for links and tags.
