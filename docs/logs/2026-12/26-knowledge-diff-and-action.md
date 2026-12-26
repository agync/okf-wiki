---
type: Log Entry
title: "Add okf-wiki diff and GitHub Action check/diff hooks"
description: "Add okf-wiki diff across renders, bundles, and Git refs, and expose optional check and diff-base inputs on the GitHub Action."
tags: [log, creation, feature, diff]
kind: Creation
status: stable
---

Added `okf-wiki diff` in [Diff two bundles or commits](../../usage/diff.md) and
linked it from [Usage](../../usage/index.md). It reports page changes, trust
tier regressions, graph node/edge deltas, new orphans, new broken links, and
check finding deltas in text, JSON, or GitHub-flavored Markdown.

Added optional `check`, `check-profile`, and `diff-base` inputs with
`sarif-file` and `diff-file` outputs to [GitHub Action](../../usage/github-action.md),
and checked off graph diff in [Graph evolution](../../design/graph-evolution.md).
