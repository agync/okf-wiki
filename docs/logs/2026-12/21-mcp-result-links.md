---
type: Log Entry
title: "MCP result links name a known host or none"
description: "MCP results link to an absolute address from --public-url or trusted forwarded headers, and otherwise label their paths and name read_page."
tags: [log, update, feature]
kind: Update
status: stable
---

A local MCP source returned `url` and `markdownUrl` as bare paths, and a model
that wanted to read a result could guess a host for the path and fetch a site
that does not exist. A local source now makes its links absolute from
`--public-url`, or under `serve --mcp --trust-forwarded` from a proxy's
forwarded headers. With neither, the links stay paths and the search, context,
planning and graph tools add a `urlNote` saying that no host is known
and that `read_page` and `read_section` read a result. The search and context
tool descriptions name those tools too.

[MCP server](../../usage/mcp.md#result-links) describes the rules,
[Configuration](../../reference/configuration.md) lists the two flags, and
[Agent access](../../reference/agent-access.md) and the
[command line](../../usage/cli.md) note the field.
