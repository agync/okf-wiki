---
type: Log Entry
title: "Agent discovery metadata, llms.txt guidance, and --mcp-url"
description: "HTML head links, HTTP Link headers, pages.json interfaces, concise llms.txt guidance, and optional --mcp-url advertise available wiki interfaces."
tags: [log, update, feature]
kind: Update
status: stable
---

Rendered pages now include `<link>` tags for the sibling Markdown source
(`rel="alternate"`, content pages only), the governing `llms.txt` and
`pages.json` (`rel="describedby"`), and an MCP endpoint (`rel="mcp"`) only when
configured or active. `okf-wiki serve` sends matching RFC 8288 `Link` response
headers on HTML `GET` and `HEAD` requests inside `--base`, percent-encoding
non-ASCII paths.

`pages.json` gains an optional top-level `interfaces` object naming `llms`,
`graph`, `searchIndex`, `searchContent`, `changes`, `health`, optional `bundle`
(per-wiki only, never on a tree aggregate), and optional `mcp`. Both single-wiki
and tree-router `llms.txt` files now include short operational guidance and the
list of interfaces actually published for that target.

`--mcp-url` (`OKF_WIKI_MCP_URL`) lets `render` and `serve` advertise an
external MCP endpoint URL or root-relative path; offline renders reject it and
emit no MCP metadata. Under `serve --mcp`, the mounted endpoint is advertised
automatically (using `--public-url` when set) unless `--mcp-url` overrides it.

See [Agent access](../../reference/agent-access.md),
[Agent access guide](../../usage/agent-access.md),
[Configuration](../../reference/configuration.md),
[Themes](../../reference/themes.md),
[Command line](../../usage/cli.md), and
[MCP server](../../usage/mcp.md).
