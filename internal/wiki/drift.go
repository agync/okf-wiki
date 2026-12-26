package wiki

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type driftResolver struct {
	repoRoot   string
	bundleRoot string
	isGit      bool
	gitTimes   map[string]time.Time
	gitChecked map[string]bool
}

func newDriftResolver(bundleRoot, repoRoot string) *driftResolver {
	if strings.TrimSpace(repoRoot) == "" {
		return nil
	}
	absRepo, err := filepath.Abs(repoRoot)
	if err != nil {
		return nil
	}
	absBundle, err := filepath.Abs(bundleRoot)
	if err != nil {
		absBundle = bundleRoot
	}
	isGit := false
	cmd := exec.Command("git", "-C", absRepo, "rev-parse", "--is-inside-work-tree")
	if out, err := cmd.Output(); err == nil && strings.TrimSpace(string(out)) == "true" {
		isGit = true
	}
	return &driftResolver{
		repoRoot:   absRepo,
		bundleRoot: absBundle,
		isGit:      isGit,
		gitTimes:   make(map[string]time.Time),
		gitChecked: make(map[string]bool),
	}
}

func (d *driftResolver) checkPage(p Page) []CheckFinding {
	if d == nil || p.Synthetic {
		return nil
	}
	baseline, hasBaseline := pageBaselineTime(p)
	var findings []CheckFinding
	seen := map[string]bool{}
	pageID := pageNodeID(p.Slug)
	file := p.Slug + ".md"

	checkExplicit := func(raw string) {
		rel, ok := d.resolveRepoPath(p.Slug, raw)
		if !ok || seen[rel] {
			return
		}
		seen[rel] = true
		abs := filepath.Join(d.repoRoot, filepath.FromSlash(rel))
		if _, err := os.Stat(abs); err != nil {
			findings = append(findings, CheckFinding{
				Rule:     "okf/drift/source-missing",
				Severity: CheckWarning,
				Page:     pageID,
				File:     file,
				Target:   rel,
				Message:  "cited repository path does not exist: " + rel,
			})
			return
		}
		if !hasBaseline {
			return
		}
		modTime, ok := d.modTime(rel, abs)
		if ok && modTime.After(baseline) {
			findings = append(findings, CheckFinding{
				Rule:     "okf/drift/code-changed",
				Severity: CheckWarning,
				Page:     pageID,
				File:     file,
				Target:   rel,
				Message:  "repository path changed after page verification (" + modTime.UTC().Format("2006-01-02") + " > " + baseline.UTC().Format("2006-01-02") + "): " + rel,
			})
		}
	}

	if p.Resource != "" {
		checkExplicit(p.Resource)
	}
	for _, s := range p.Sources {
		if s.Resource != "" {
			checkExplicit(s.Resource)
		}
	}
	for _, pattern := range p.Watches {
		pattern = strings.TrimSpace(pattern)
		if pattern == "" {
			continue
		}
		matches := d.matchGlob(pattern)
		for _, rel := range matches {
			if seen[rel] {
				continue
			}
			seen[rel] = true
			if !hasBaseline {
				continue
			}
			abs := filepath.Join(d.repoRoot, filepath.FromSlash(rel))
			modTime, ok := d.modTime(rel, abs)
			if ok && modTime.After(baseline) {
				findings = append(findings, CheckFinding{
					Rule:     "okf/drift/code-changed",
					Severity: CheckWarning,
					Page:     pageID,
					File:     file,
					Target:   rel,
					Message:  "watched path changed after page verification (" + modTime.UTC().Format("2006-01-02") + " > " + baseline.UTC().Format("2006-01-02") + "): " + rel,
				})
			}
		}
	}
	return findings
}

// resolveRepoPath accepts relative paths escaping the bundle into repoRoot
// (such as ../internal/wiki/watch.go) and rejects URLs, free-text descriptors,
// bundle-internal paths, and paths that escape repoRoot.
func (d *driftResolver) resolveRepoPath(fromSlug, raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.ContainsAny(raw, " \t\r\n") || isExternalRef(raw) {
		return "", false
	}
	target, _ := splitOrFrag(raw)
	target = decodePathTarget(target)
	if target == "" || strings.ContainsRune(target, '\x00') || strings.HasPrefix(target, "/") {
		return "", false
	}
	pageDir := filepath.Dir(filepath.Join(d.bundleRoot, filepath.FromSlash(fromSlug+".md")))
	candidate := filepath.Clean(filepath.Join(pageDir, filepath.FromSlash(target)))
	// Paths inside the bundle belong to link/concept checks, not code-drift.
	if insideRoot(d.bundleRoot, candidate) {
		return "", false
	}
	realRepo, err := filepath.EvalSymlinks(d.repoRoot)
	if err != nil {
		return "", false
	}
	rel, err := filepath.Rel(d.repoRoot, candidate)
	if err != nil {
		absCand, absErr := filepath.Abs(candidate)
		if absErr != nil {
			return "", false
		}
		rel, err = filepath.Rel(realRepo, absCand)
		if err != nil {
			return "", false
		}
	}
	if rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	// Validate the target or its deepest existing ancestor so a symlinked
	// parent directory cannot escape repoRoot for a missing file.
	probe := candidate
	for {
		if _, err := os.Lstat(probe); err == nil {
			if !insideRoot(d.repoRoot, probe) {
				return "", false
			}
			break
		}
		parent := filepath.Dir(probe)
		if parent == probe {
			break
		}
		probe = parent
	}
	return filepath.ToSlash(rel), true
}

func (d *driftResolver) matchGlob(pattern string) []string {
	pat := path.Clean(strings.TrimPrefix(filepath.ToSlash(pattern), "/"))
	if pat == "." || pat == ".." || strings.HasPrefix(pat, "../") {
		return nil
	}
	var out []string
	if !strings.Contains(pat, "**") {
		absPat := filepath.Join(d.repoRoot, filepath.FromSlash(pat))
		matches, err := filepath.Glob(absPat)
		if err != nil {
			return nil
		}
		for _, m := range matches {
			if !insideRoot(d.repoRoot, m) {
				continue
			}
			info, err := os.Stat(m)
			if err != nil || info.IsDir() {
				continue
			}
			rel, err := filepath.Rel(d.repoRoot, m)
			if err != nil {
				continue
			}
			out = append(out, filepath.ToSlash(rel))
		}
		sort.Strings(out)
		return out
	}
	allowDot := strings.HasPrefix(pat, ".") || strings.Contains(pat, "/.")
	_ = filepath.WalkDir(d.repoRoot, func(p string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.IsDir() {
			if entry.Name() == ".git" {
				return filepath.SkipDir
			}
			if !allowDot && strings.HasPrefix(entry.Name(), ".") && p != d.repoRoot {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(d.repoRoot, p)
		if err != nil {
			return nil
		}
		relSlash := filepath.ToSlash(rel)
		if matchDoublestar(pat, relSlash) && insideRoot(d.repoRoot, p) {
			out = append(out, relSlash)
		}
		return nil
	})
	sort.Strings(out)
	return out
}

func matchDoublestar(pattern, target string) bool {
	patParts := strings.Split(pattern, "/")
	tgtParts := strings.Split(target, "/")
	memo := make([]int8, (len(patParts)+1)*(len(tgtParts)+1))
	stride := len(tgtParts) + 1
	var match func(pi, ti int) bool
	match = func(pi, ti int) bool {
		idx := pi*stride + ti
		if memo[idx] != 0 {
			return memo[idx] == 1
		}
		ok := false
		if pi == len(patParts) {
			ok = ti == len(tgtParts)
		} else if patParts[pi] == "**" {
			ok = match(pi+1, ti) || (ti < len(tgtParts) && match(pi, ti+1))
		} else if ti < len(tgtParts) {
			m, err := path.Match(patParts[pi], tgtParts[ti])
			ok = err == nil && m && match(pi+1, ti+1)
		}
		if ok {
			memo[idx] = 1
		} else {
			memo[idx] = -1
		}
		return ok
	}
	return match(0, 0)
}

func (d *driftResolver) modTime(rel, abs string) (time.Time, bool) {
	if d.isGit {
		if d.gitChecked[rel] {
			if t, ok := d.gitTimes[rel]; ok {
				return t, true
			}
		} else {
			d.gitChecked[rel] = true
			cmd := exec.Command("git", "-C", d.repoRoot, "log", "-1", "--format=%cI", "--", rel)
			out, err := cmd.Output()
			if err == nil {
				line := strings.TrimSpace(string(bytes.TrimSpace(out)))
				if t, ok := parseOKFTime(line); ok {
					d.gitTimes[rel] = t.UTC()
					return t.UTC(), true
				}
			}
		}
	}
	info, err := os.Stat(abs)
	if err != nil {
		return time.Time{}, false
	}
	return info.ModTime().UTC(), true
}

// pageBaselineTime returns the latest valid verification timestamp that is
// current against generated.at, falling back to generated.at.
func pageBaselineTime(p Page) (time.Time, bool) {
	var gen time.Time
	hasGen := false
	if strings.TrimSpace(p.GeneratedAt) != "" {
		if t, ok := parseOKFTime(p.GeneratedAt); ok {
			gen = t.UTC()
			hasGen = true
		}
	}
	var latest time.Time
	hasVerified := false
	for _, v := range p.Verified {
		t, ok := parseOKFTime(v.At)
		if !ok {
			continue
		}
		t = t.UTC()
		if hasGen && t.Before(gen) {
			continue
		}
		if !hasVerified || t.After(latest) {
			latest = t
			hasVerified = true
		}
	}
	if hasVerified {
		return latest, true
	}
	if hasGen {
		return gen, true
	}
	return time.Time{}, false
}
