---
type: Log Entry
title: "Add rules.json, rules_for, trust-graded context and receipts"
description: "Emit rules.json for point-of-use verbatim rules, add okf-wiki rules and MCP rules_for, add minTrust and warnings to context_for, and log JSONL retrieval receipts."
tags: [log, creation, feature, agents]
kind: Creation
status: stable
---

Added `rules.json`, `okf-wiki rules`, and the MCP `rules_for` tool in
[Agent access](../../reference/agent-access.md) and [MCP server](../../usage/mcp.md).
Rules are returned verbatim and match `applies_to` / `x-applies-to` globs, page
type, tags, and task keywords while excluding deprecated entries.

Added `minTrust`, epistemic warnings (`draft`, `deprecated`, `superseded_by`,
`stale`, `unverified`), and structured `receipt` accounting to `context_for`,
plus optional `--access-log` (`OKF_WIKI_ACCESS_LOG`) JSONL receipts documented
in [Configuration](../../reference/configuration.md).
