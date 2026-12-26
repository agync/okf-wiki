---
type: Guide
title: Diff two bundles or commits
description: Compare pages, trust tiers, graph topology, and health findings across renders, bundles, or Git refs with okf-wiki diff.
tags: [usage, diff, ci]
---

# Diff two bundles or commits

`okf-wiki diff` compares two bundles, two rendered output directories, or the
current bundle against a Git ref. It reports added, changed, and removed pages,
trust regressions (such as `human-reviewed` dropping to `unverified`), graph
node and edge deltas, new orphans, new broken links, and health finding deltas.

## Run it

```bash
okf-wiki diff ./base-site ./head-site
okf-wiki diff --git-base origin/main --content ./docs --repo . --markdown
okf-wiki diff --git-base HEAD~1 --content ./docs --repo . --json --fail-on-regression
```

| Flag | Meaning |
| :--- | :--- |
| `--base-dir DIR` | Base bundle or rendered directory (or first positional argument). |
| `--head-dir DIR` | Head bundle or rendered directory (or second positional argument). |
| `--git-base REF` | Compare the working bundle against `REF` via `git archive`. |
| `--content DIR` | Bundle directory when using `--git-base`. |
| `--repo DIR` | Repository root when using `--git-base`. Default `.`. |
| `--json` | Write the full diff as JSON. |
| `--markdown` | Write a GitHub-flavored Markdown summary. |
| `--fail-on-regression` | Exit 1 on trust regressions, new broken links, or new error findings. |

## Git archive mode

`--git-base` extracts the bundle subdirectory from the target Git ref into a
temporary directory with `git archive`, so it never modifies the working tree or
switches branches. If the bundle directory does not yet exist at `--git-base`,
every page in the working tree counts as added.

## In CI

Pass `diff-base` (and optionally `check: true`) to the GitHub Action to append
the Markdown delta to the job summary and expose `diff-file` and `sarif-file`
outputs. See [GitHub Action](github-action.md).

## See also

- [Check a bundle](check.md)
- [Graph evolution](../design/graph-evolution.md)
- [GitHub Action](github-action.md)
