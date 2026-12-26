---
type: Guide
title: Check a bundle
description: Validate OKF v0.3 rules, provenance, heading anchors, near-duplicate subjects, and code-drift with okf-wiki check.
tags: [usage, check, health, ci]
---

# Check a bundle

`okf-wiki check` runs deterministic validation, provenance, link, duplicate,
and repository code-drift checks over a bundle without rendering HTML. The same
findings are also merged into `health.json` on every render so the MCP `health`
tool reports them.

## Run it

```bash
okf-wiki check --content ./docs
okf-wiki check --content ./docs --repo . --profile docs
okf-wiki check --content ./docs --sarif --exit-zero > okf.sarif
```

| Flag | Meaning |
| :--- | :--- |
| `--content DIR` | The OKF bundle to check. Auto-detected when omitted. |
| `--repo DIR` | Repository root used for code-drift checks. |
| `--profile NAME` | Policy profile: `default`, `docs`, or `research`. |
| `--duplicate-threshold F` | Jaccard token overlap threshold for cross-subject near-duplicates. Default `0.55`. |
| `--json` | Write the full report as JSON. |
| `--sarif` | Write SARIF 2.1.0 JSON for code scanning. |
| `--strict` | Exit 1 on warnings as well as errors. |
| `--exit-zero` | Always exit 0 after printing findings (useful before SARIF upload). |

## Rule families

| Rule ID | Severity | What it catches |
| :--- | :--- | :--- |
| `okf/lifecycle/status-invalid` | error | `status` outside `draft`, `stable`, or `deprecated`. |
| `okf/lifecycle/stale-after-invalid` | error | `stale_after` that cannot be parsed as RFC 3339 date or date-time. |
| `okf/lifecycle/stale` | warning | `stale_after` in the past. |
| `okf/trust/actor-convention` | warning | `verified[].by` lacking a scheme prefix (`human:`, `process:`, `team:`) or `agent/version`. |
| `okf/trust/verified-stale` | warning | `verified` events older than `generated.at`, leaving the trust tier `unverified`. |
| `okf/computation/not-attestable` | warning | `type: Attested Computation` missing `runtime` or `attester.resource`. |
| `okf/frontmatter/invalid` | warning | Frontmatter fields or entries ignored because of invalid shape or missing required keys. |
| `okf/frontmatter/title-length` | warning | Titles longer than 80 characters or containing a line break. |
| `okf/sources/id-duplicate` | warning | Duplicate `sources[].id` on a page. |
| `okf/sources/footnote-unmatched` | warning | Body footnote whose label matches no `sources[].id` on a page declaring `sources`. |
| `okf/sources/missing-on-typed` | warning | Typed entries without `sources` (`Decision` and `Evaluation` by default; most non-index/log concepts in `research`). |
| `okf/links/broken` | warning | Broken in-bundle Markdown link targets. |
| `okf/links/broken-anchor` | warning | In-bundle Markdown link `#fragment` missing from the target page headings. |
| `okf/health/near-duplicate` | warning | Distinct subjects across directories with high title and description overlap. Role siblings (`overview`, `report`, `evidence`) in the same subject directory are skipped. |
| `okf/drift/code-changed` | warning | Cited or watched repository file modified after the page baseline timestamp. |
| `okf/drift/source-missing` | warning | Explicit cited repository path that does not exist under `--repo`. |

## Code-drift detection

When `--repo` is set, `okf-wiki check` inspects repository-relative paths in:

- `resource` and `sources[].resource` (for example `../internal/wiki/watch.go`),
- optional `x-watches` globs relative to the repository root (for example `internal/wiki/graph*.go` or `internal/wiki/**/*.go`).

A page's baseline timestamp is its latest valid current `verified[].at`, or
`generated.at` when no current verification exists. File modification times come
from `git log -1 --format=%cI` inside the repository, falling back to the
filesystem modification time when outside Git or untracked.

Paths that resolve inside the bundle are handled by link checks, and paths that
escape `--repo` are ignored.

## See also

- [OKF v0.3 support](../reference/okf-v03.md)
- [Agent access](../reference/agent-access.md)
- [Configuration](../reference/configuration.md)
