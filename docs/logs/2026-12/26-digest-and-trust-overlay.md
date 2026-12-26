---
type: Log Entry
title: "Add static digest briefing and graph trust overlay"
description: "Emit digest.html and digest.json per wiki and across trees, add the MCP digest tool, and add a Color by trust overlay to graph.html."
tags: [log, creation, feature, digest, graph]
kind: Creation
status: stable
---

Added `digest.html`, `digest.json`, and the MCP `digest` tool in
[Digest briefing](../../usage/digest.md) and linked it from
[Usage](../../usage/index.md). The attention queue ranks pages by inbound link
degree times trust gap weight across drifted, stale, unverified, draft, and
broken-link signals, with `All`, `30d`, and `7d` client-side log filtering.

Added additive `trust`, `stale`, and `drifted` fields to `graph.json` nodes and
a `Color by trust` Display option (`?color=trust`) in `graph.html`. Updated
[Capability candidates](../../design/capability-candidates.md).
