package wiki

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

const rulesVersion = 1

// RuleEntry holds one verbatim rule, invariant, guidance, or decision page.
type RuleEntry struct {
	PageID      string   `json:"pageId"`
	Title       string   `json:"title"`
	Description string   `json:"description,omitempty"`
	Type        string   `json:"type"`
	Status      string   `json:"status,omitempty"`
	Trust       string   `json:"trust,omitempty"`
	URL         string   `json:"url"`
	MarkdownURL string   `json:"markdownUrl,omitempty"`
	ContentHash string   `json:"contentHash,omitempty"`
	Site        string   `json:"site,omitempty"`
	SiteKey     string   `json:"siteKey,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	AppliesTo   []string `json:"appliesTo,omitempty"`
	Text        string   `json:"text"`
}

// RulesIndex is rules.json: verbatim project rules indexed for point-of-use delivery.
type RulesIndex struct {
	Version     int         `json:"version"`
	GeneratedAt string      `json:"generatedAt,omitempty"`
	RenderID    string      `json:"renderId,omitempty"`
	Rules       []RuleEntry `json:"rules"`
}

// RulesQuery filters rules for a file path, page type, tags, or task keywords.
type RulesQuery struct {
	Path         string   `json:"path,omitempty"`
	PageType     string   `json:"pageType,omitempty"`
	Tags         []string `json:"tags,omitempty"`
	Task         string   `json:"task,omitempty"`
	IncludeDraft bool     `json:"includeDraft,omitempty"`
}

// RulesResponse returns verbatim matching rules ordered by specificity.
type RulesResponse struct {
	Total   int         `json:"total"`
	Rules   []RuleEntry `json:"rules"`
	Errors  []string    `json:"errors,omitempty"`
	URLNote string      `json:"urlNote,omitempty"`
}

func isRulePage(p Page) bool {
	if p.Synthetic {
		return false
	}
	if len(p.AppliesTo) > 0 {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(p.Type)) {
	case "rule", "invariant", "guidance", "decision":
		return true
	}
	return false
}

// BuildRulesIndex extracts rule pages with verbatim Markdown bodies.
func (r *Renderer) BuildRulesIndex(pages []AgentPage) RulesIndex {
	base := r.agentURLBase()
	rules := []RuleEntry{}
	for _, s := range r.sections {
		for _, p := range s.Pages {
			if !isRulePage(p) {
				continue
			}
			rules = append(rules, RuleEntry{
				PageID:      pageNodeID(p.Slug),
				Title:       pageTitle(p),
				Description: p.Description,
				Type:        p.Type,
				Status:      p.Status,
				Trust:       p.TrustTier,
				URL:         base + encodeURIPath(p.Slug) + ".html",
				MarkdownURL: base + encodeURIPath(p.Slug) + ".md",
				ContentHash: p.sourceHash,
				Tags:        p.Tags,
				AppliesTo:   p.AppliesTo,
				Text:        strings.TrimSpace(p.ruleText),
			})
		}
	}
	return RulesIndex{
		Version:     rulesVersion,
		GeneratedAt: r.generatedAt,
		RenderID:    agentRenderID(pages),
		Rules:       rules,
	}
}

func writeRulesIndex(dir string, idx RulesIndex) error {
	if idx.Version == 0 {
		idx.Version = rulesVersion
	}
	if idx.Rules == nil {
		idx.Rules = []RuleEntry{}
	}
	b, err := json.Marshal(idx)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "rules.json"), b, 0o644)
}

// LoadRulesIndex reads rules.json from a rendered site directory.
func LoadRulesIndex(dir string) (RulesIndex, error) {
	return LoadRulesIndexFrom(func(name string) ([]byte, error) {
		return os.ReadFile(filepath.Join(dir, name))
	})
}

func LoadRulesIndexFrom(read SourceReader) (RulesIndex, error) {
	raw, err := read("rules.json")
	if err != nil {
		return RulesIndex{}, fmt.Errorf("read rules.json: %w", err)
	}
	var idx RulesIndex
	if err := json.Unmarshal(raw, &idx); err != nil {
		return RulesIndex{}, fmt.Errorf("decode rules.json: %w", err)
	}
	return idx, nil
}

// Match returns rules that apply to q, ordered most-specific first.
// Deprecated rules are always skipped; drafts are skipped unless IncludeDraft is set.
func (idx RulesIndex) Match(q RulesQuery) RulesResponse {
	type scoredRule struct {
		entry RuleEntry
		score int
	}
	cleanPath := strings.TrimPrefix(path.Clean(filepath.ToSlash(strings.TrimSpace(q.Path))), "/")
	if cleanPath == "." {
		cleanPath = ""
	}
	wantType := strings.ToLower(strings.TrimSpace(q.PageType))
	taskTokens, _ := similarTokens(q.Task)
	tagSet := make(map[string]bool, len(q.Tags))
	for _, t := range q.Tags {
		if tt := strings.ToLower(strings.TrimSpace(t)); tt != "" {
			tagSet[tt] = true
		}
	}

	var matched []scoredRule
	for _, rule := range idx.Rules {
		status := strings.ToLower(strings.TrimSpace(rule.Status))
		if status == "deprecated" {
			continue
		}
		if status == "draft" && !q.IncludeDraft {
			continue
		}

		score := 0
		if len(rule.AppliesTo) > 0 {
			if cleanPath != "" {
				hit := false
				for _, pat := range rule.AppliesTo {
					if rulePatternMatches(pat, cleanPath) {
						hit = true
						break
					}
				}
				if !hit {
					continue
				}
				score += 100
			} else if len(tagSet) == 0 && wantType == "" && len(taskTokens) == 0 {
				// Global unfiltered queries include scoped rules too.
				score += 10
			} else {
				continue
			}
		} else {
			// Unscoped rules are global invariants and apply across all paths.
			score += 10
		}

		if wantType != "" {
			if strings.ToLower(strings.TrimSpace(rule.Type)) == wantType {
				score += 40
			} else {
				hasTagType := false
				for _, t := range rule.Tags {
					if strings.ToLower(strings.TrimSpace(t)) == wantType {
						hasTagType = true
						break
					}
				}
				if !hasTagType && len(rule.AppliesTo) == 0 {
					continue
				}
				if hasTagType {
					score += 20
				}
			}
		}

		if len(tagSet) > 0 {
			tagHits := 0
			for _, t := range rule.Tags {
				if tagSet[strings.ToLower(strings.TrimSpace(t))] {
					tagHits++
				}
			}
			if tagHits == 0 && score < 100 {
				continue
			}
			score += tagHits * 25
		}

		if len(taskTokens) > 0 {
			hay := strings.ToLower(rule.Title + " " + rule.Description + " " + strings.Join(rule.Tags, " "))
			taskHits := 0
			for _, tok := range taskTokens {
				if strings.Contains(hay, tok) {
					taskHits++
				}
			}
			if taskHits == 0 && score < 100 {
				continue
			}
			score += taskHits * 15
		}

		matched = append(matched, scoredRule{entry: rule, score: score})
	}

	sort.SliceStable(matched, func(i, j int) bool {
		if matched[i].score != matched[j].score {
			return matched[i].score > matched[j].score
		}
		return matched[i].entry.PageID < matched[j].entry.PageID
	})

	out := make([]RuleEntry, 0, len(matched))
	for _, m := range matched {
		out = append(out, m.entry)
	}
	return RulesResponse{Total: len(out), Rules: out}
}

func rulePatternMatches(pattern, target string) bool {
	pat := path.Clean(strings.TrimPrefix(filepath.ToSlash(strings.TrimSpace(pattern)), "/"))
	if pat == "" || pat == "." {
		return false
	}
	if strings.Contains(pat, "**") {
		return matchDoublestar(pat, target)
	}
	if strings.ContainsAny(pat, "*?[") {
		ok, err := path.Match(pat, target)
		return err == nil && ok
	}
	return target == pat || strings.HasPrefix(target, strings.TrimSuffix(pat, "/")+"/")
}
