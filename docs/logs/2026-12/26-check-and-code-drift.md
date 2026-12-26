---
type: Log Entry
title: "Add okf-wiki check with provenance health and code-drift"
description: "Add the okf-wiki check command, SARIF 2.1.0 output, x-watches code-drift checks, and merge page-level findings into health.json."
tags: [log, creation, feature, check]
kind: Creation
status: stable
---

Added `okf-wiki check` in [Check a bundle](../../usage/check.md) and linked it
from [Usage](../../usage/index.md).

It validates OKF v0.3 lifecycle and trust rules, duplicate source IDs,
unmatched footnotes on pages declaring `sources`, broken `#anchor` links,
subject-aware near-duplicates across directories, and repository code-drift via
`resource`, `sources[].resource`, and `x-watches` globs when `--repo` is set.
Findings emit as text, JSON, or SARIF 2.1.0, and merge into `health.json` on
render.
