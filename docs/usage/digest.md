---
type: Guide
title: Digest briefing
description: Review unverified hubs, code-drifted pages, stale entries, open drafts, decisions, and recent changes in digest.html and digest.json.
tags: [usage, digest, trust, health]
---

# Digest briefing

Every render emits `digest.html` and `digest.json` beside `graph.html` and
`health.json`. In a multi-site tree, each wiki writes its own pair and the tree
base writes an aggregated briefing across every rendered wiki.

## What it ranks

The attention queue orders pages by `(inboundLinks + 1) * trustGapWeight`:

| Signal | Weight |
| :--- | ---: |
| Code-drifted (`okf/drift/code-changed` or `source-missing`) | +4 |
| Stale (`stale_after` expired or malformed) | +3 |
| Unverified (non-index, non-log page) | +2 |
| Open `draft` | +2 |
| Outbound broken link | +2 |

High-centrality hubs with missing verification or code drift therefore appear
above isolated leaves.

## Window filtering and MCP

`digest.html` works offline with no external requests and provides `All`, `30d`,
and `7d` buttons to filter the recent change log entries client-side.

The MCP `digest` tool reads `digest.json` and accepts an optional `source` and
`days` window.

## See also

- [Check a bundle](check.md)
- [Graph view](graph.md)
- [Agent access](../reference/agent-access.md)
