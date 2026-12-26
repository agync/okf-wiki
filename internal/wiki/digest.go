package wiki

import (
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const digestVersion = 1

// DigestSummary holds top-level counts for the human briefing view.
type DigestSummary struct {
	TotalPages     int `json:"totalPages"`
	HumanReviewed  int `json:"humanReviewed"`
	MachineConfirm int `json:"machineConfirmed"`
	Unverified     int `json:"unverified"`
	Drafts         int `json:"drafts"`
	Stale          int `json:"stale"`
	Drifted        int `json:"drifted"`
	Decisions      int `json:"decisions"`
	RecentChanges  int `json:"recentChanges"`
	AttentionItems int `json:"attentionItems"`
}

// DigestItem is one page highlighted for human review or tracking.
type DigestItem struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	URL          string   `json:"url"`
	MarkdownURL  string   `json:"markdownUrl,omitempty"`
	Section      string   `json:"section,omitempty"`
	Site         string   `json:"site,omitempty"`
	SiteKey      string   `json:"siteKey,omitempty"`
	Type         string   `json:"type,omitempty"`
	Status       string   `json:"status,omitempty"`
	Trust        string   `json:"trust,omitempty"`
	Degree       int      `json:"degree"`
	Score        int      `json:"score"`
	Reasons      []string `json:"reasons,omitempty"`
	Date         string   `json:"date,omitempty"`
	SupersededBy string   `json:"supersededBy,omitempty"`
}

// DigestLogItem is one dated log entry summarized in the digest.
type DigestLogItem struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	Site        string `json:"site,omitempty"`
	Date        string `json:"date"`
	Kind        string `json:"kind,omitempty"`
	Description string `json:"description,omitempty"`
}

// Digest is digest.json: the deterministic human attention briefing.
type Digest struct {
	Version       int             `json:"version"`
	GeneratedAt   string          `json:"generatedAt,omitempty"`
	RenderID      string          `json:"renderId,omitempty"`
	Summary       DigestSummary   `json:"summary"`
	Attention     []DigestItem    `json:"attention"`
	RecentChanges []DigestLogItem `json:"recentChanges"`
	Drafts        []DigestItem    `json:"drafts"`
	Stale         []DigestItem    `json:"stale"`
	Drifted       []DigestItem    `json:"drifted"`
	Decisions     []DigestItem    `json:"decisions"`
}

// BuildDigest ranks pages needing human attention by (inDegree + 1) * trustGapWeight
// and groups open drafts, stale/drifted pages, decisions, and recent log entries.
func BuildDigest(pages []AgentPage, graph GraphIndex, health GraphHealth, generatedAt string) Digest {
	now, err := time.Parse("2006-01-02", generatedAt)
	if err != nil {
		now = time.Now().UTC()
	}
	inDegree := map[string]int{}
	brokenFrom := map[string]bool{}
	for _, e := range graph.Edges {
		if e.Kind == "link" {
			inDegree[e.To]++
		}
	}
	for _, bl := range health.BrokenLinks {
		brokenFrom[bl.From] = true
	}
	driftedSet := map[string]bool{}
	for _, dp := range health.Drifted {
		driftedSet[dp.ID] = true
	}

	d := Digest{
		Version:       digestVersion,
		GeneratedAt:   generatedAt,
		RenderID:      agentRenderID(pages),
		Attention:     []DigestItem{},
		RecentChanges: []DigestLogItem{},
		Drafts:        []DigestItem{},
		Stale:         []DigestItem{},
		Drifted:       []DigestItem{},
		Decisions:     []DigestItem{},
	}

	for _, p := range pages {
		d.Summary.TotalPages++
		switch p.Trust {
		case trustHuman:
			d.Summary.HumanReviewed++
		case trustMachine:
			d.Summary.MachineConfirm++
		default:
			d.Summary.Unverified++
		}

		isLog := strings.EqualFold(strings.TrimSpace(p.Type), "Log Entry")
		isIdx := isIndexPage(p.ID)
		isStale := staleStatus(p.StaleAfter, now) != staleFresh
		isDrifted := driftedSet[p.ID]
		isDraft := strings.EqualFold(strings.TrimSpace(p.Status), "draft")
		isDecision := strings.EqualFold(strings.TrimSpace(p.Type), "Decision")

		date := extractDigestDate(p)
		if isLog && date != "" {
			d.RecentChanges = append(d.RecentChanges, DigestLogItem{
				ID:          p.ID,
				Title:       p.Title,
				URL:         p.URL,
				Site:        p.Site,
				Date:        date,
				Description: p.Description,
			})
		}

		item := DigestItem{
			ID:           p.ID,
			Title:        p.Title,
			URL:          p.URL,
			MarkdownURL:  p.MarkdownURL,
			Section:      p.Section,
			Site:         p.Site,
			SiteKey:      p.SiteKey,
			Type:         p.Type,
			Status:       p.Status,
			Trust:        p.Trust,
			Degree:       inDegree[p.ID],
			Date:         date,
			SupersededBy: p.SupersededBy,
		}

		if isDraft {
			d.Drafts = append(d.Drafts, item)
		}
		if isStale {
			d.Stale = append(d.Stale, item)
		}
		if isDrifted {
			d.Drifted = append(d.Drifted, item)
		}
		if isDecision {
			d.Decisions = append(d.Decisions, item)
		}

		weight := 0
		var reasons []string
		if isDrifted {
			weight += 4
			reasons = append(reasons, "drifted")
		}
		if isStale {
			weight += 3
			reasons = append(reasons, "stale")
		}
		if (p.Trust == "" || p.Trust == trustUnverified) && !isLog && !isIdx {
			weight += 2
			reasons = append(reasons, "unverified")
		}
		if isDraft {
			weight += 2
			reasons = append(reasons, "draft")
		}
		if brokenFrom[p.ID] {
			weight += 2
			reasons = append(reasons, "broken-links")
		}
		if weight > 0 {
			item.Score = (inDegree[p.ID] + 1) * weight
			item.Reasons = reasons
			d.Attention = append(d.Attention, item)
		}
	}

	sort.Slice(d.Attention, func(i, j int) bool {
		if d.Attention[i].Score != d.Attention[j].Score {
			return d.Attention[i].Score > d.Attention[j].Score
		}
		return d.Attention[i].ID < d.Attention[j].ID
	})
	sort.Slice(d.RecentChanges, func(i, j int) bool {
		if d.RecentChanges[i].Date != d.RecentChanges[j].Date {
			return d.RecentChanges[i].Date > d.RecentChanges[j].Date
		}
		return d.RecentChanges[i].ID < d.RecentChanges[j].ID
	})
	sort.Slice(d.Decisions, func(i, j int) bool {
		if d.Decisions[i].Date != d.Decisions[j].Date {
			return d.Decisions[i].Date > d.Decisions[j].Date
		}
		return d.Decisions[i].ID < d.Decisions[j].ID
	})
	sort.Slice(d.Drafts, func(i, j int) bool { return d.Drafts[i].ID < d.Drafts[j].ID })
	sort.Slice(d.Stale, func(i, j int) bool { return d.Stale[i].ID < d.Stale[j].ID })
	sort.Slice(d.Drifted, func(i, j int) bool { return d.Drifted[i].ID < d.Drifted[j].ID })

	d.Summary.Drafts = len(d.Drafts)
	d.Summary.Stale = len(d.Stale)
	d.Summary.Drifted = len(d.Drifted)
	d.Summary.Decisions = len(d.Decisions)
	d.Summary.RecentChanges = len(d.RecentChanges)
	d.Summary.AttentionItems = len(d.Attention)
	return d
}

// FilterDays returns a copy of d with dated RecentChanges narrowed to the last
// N days relative to GeneratedAt. Non-positive days returns d unchanged.
func (d Digest) FilterDays(days int) Digest {
	if days <= 0 {
		return d
	}
	now, err := time.Parse("2006-01-02", d.GeneratedAt)
	if err != nil {
		now = time.Now().UTC()
	}
	cutoff := now.AddDate(0, 0, -days).Format("2006-01-02")
	out := d
	filtered := []DigestLogItem{}
	for _, rc := range d.RecentChanges {
		if rc.Date >= cutoff {
			filtered = append(filtered, rc)
		}
	}
	out.RecentChanges = filtered
	out.Summary.RecentChanges = len(filtered)
	return out
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func extractDigestDate(p AgentPage) string {
	slug := similarSlug(p.ID)
	if len(slug) >= len("logs/2026-12/26") && strings.HasPrefix(slug, "logs/") {
		rest := strings.TrimPrefix(slug, "logs/")
		if len(rest) >= 10 && rest[4] == '-' && rest[7] == '/' &&
			allDigits(rest[:4]) && allDigits(rest[5:7]) && allDigits(rest[8:10]) {
			return rest[:7] + "-" + rest[8:10]
		}
		if len(rest) >= 10 && rest[4] == '/' && rest[7] == '/' &&
			allDigits(rest[:4]) && allDigits(rest[5:7]) && allDigits(rest[8:10]) {
			return rest[:4] + "-" + rest[5:7] + "-" + rest[8:10]
		}
	}
	if len(p.GeneratedAt) >= 10 {
		return p.GeneratedAt[:10]
	}
	return ""
}

func (r *Renderer) writeDigest(dir string, d Digest) error {
	b, err := json.Marshal(d)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "digest.json"), b, 0o644); err != nil {
		return err
	}
	shell := *r
	shell.sections = nil
	shell.digestPage = true
	html, err := shell.RenderPage(Page{
		Slug:        "digest",
		Title:       "Digest",
		Description: "Attention queue, trust coverage, open drafts, drifted pages, and recent changes.",
		Body:        digestHTMLBody(d, r.urlBase()),
		Synthetic:   true,
	})
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "digest.html"), []byte(html), 0o644)
}

func digestHTMLBody(d Digest, base string) string {
	var b strings.Builder
	s := d.Summary
	b.WriteString(`<div class="digest-app" id="digestApp" data-generated="`)
	b.WriteString(template.HTMLEscapeString(d.GeneratedAt))
	b.WriteString(`">`)

	b.WriteString(`<div class="digest-summary" role="group" aria-label="Wiki health summary">`)
	stat := func(label string, val int) {
		fmt.Fprintf(&b, `<div class="digest-stat"><span class="digest-stat-val">%d</span><span class="digest-stat-label">%s</span></div>`, val, template.HTMLEscapeString(label))
	}
	stat("Pages", s.TotalPages)
	stat("Human-reviewed", s.HumanReviewed)
	stat("Unverified", s.Unverified)
	stat("Drifted", s.Drifted)
	stat("Stale", s.Stale)
	stat("Drafts", s.Drafts)
	b.WriteString(`</div>`)

	b.WriteString(`<div class="digest-filters" role="group" aria-label="Recent changes window">`)
	b.WriteString(`<button type="button" class="digest-win is-active" data-days="0">All</button>`)
	b.WriteString(`<button type="button" class="digest-win" data-days="30">30d</button>`)
	b.WriteString(`<button type="button" class="digest-win" data-days="7">7d</button>`)
	b.WriteString(`</div>`)

	renderItems := func(heading string, items []DigestItem, limit int) {
		fmt.Fprintf(&b, `<h2>%s</h2>`, template.HTMLEscapeString(heading))
		if len(items) == 0 {
			b.WriteString(`<p>None.</p>`)
			return
		}
		if limit > 0 && len(items) > limit {
			items = items[:limit]
		}
		b.WriteString(`<div class="digest-table-wrap"><table><thead><tr><th scope="col">Page</th><th scope="col">Type</th><th scope="col">Trust</th><th scope="col">Inbound</th><th scope="col">Reasons</th></tr></thead><tbody>`)
		for _, it := range items {
			trust := it.Trust
			if trust == "" {
				trust = trustUnverified
			}
			label := it.Title
			if it.Site != "" {
				label = it.Site + ": " + label
			}
			fmt.Fprintf(&b, `<tr><td><a href="%s">%s</a></td><td>%s</td><td>%s</td><td>%d</td><td>%s</td></tr>`,
				template.HTMLEscapeString(it.URL),
				template.HTMLEscapeString(label),
				template.HTMLEscapeString(it.Type),
				template.HTMLEscapeString(trust),
				it.Degree,
				template.HTMLEscapeString(strings.Join(it.Reasons, ", ")),
			)
		}
		b.WriteString(`</tbody></table></div>`)
	}

	renderItems("Attention queue", d.Attention, 25)

	b.WriteString(`<h2>Recent changes</h2>`)
	if len(d.RecentChanges) == 0 {
		b.WriteString(`<p>No dated log entries.</p>`)
	} else {
		b.WriteString(`<ul class="digest-log-list" id="digestLogList">`)
		for _, rc := range d.RecentChanges {
			label := rc.Title
			if rc.Site != "" {
				label = rc.Site + ": " + label
			}
			fmt.Fprintf(&b, `<li data-date="%s"><span class="digest-date">%s</span> <a href="%s">%s</a>`,
				template.HTMLEscapeString(rc.Date),
				template.HTMLEscapeString(rc.Date),
				template.HTMLEscapeString(rc.URL),
				template.HTMLEscapeString(label),
			)
			if rc.Description != "" {
				fmt.Fprintf(&b, `<span class="digest-desc"> %s</span>`, template.HTMLEscapeString(rc.Description))
			}
			b.WriteString(`</li>`)
		}
		b.WriteString(`</ul>`)
	}

	if len(d.Drifted) > 0 {
		renderItems("Code-drifted pages", d.Drifted, 0)
	}
	if len(d.Stale) > 0 {
		renderItems("Stale pages", d.Stale, 0)
	}
	if len(d.Drafts) > 0 {
		renderItems("Open drafts", d.Drafts, 0)
	}
	if len(d.Decisions) > 0 {
		renderItems("Decisions", d.Decisions, 20)
	}

	b.WriteString(`<p><a href="`)
	b.WriteString(template.HTMLEscapeString(base + "digest.json"))
	b.WriteString(`">digest.json</a></p></div>`)
	b.WriteString(`<script>(function(){var app=document.getElementById('digestApp');if(!app)return;var list=document.getElementById('digestLogList');if(!list)return;var gen=app.getAttribute('data-generated')||'';var base=gen?new Date(gen+'T00:00:00Z'):new Date();var btns=app.querySelectorAll('.digest-win');btns.forEach(function(btn){btn.addEventListener('click',function(){var days=parseInt(btn.getAttribute('data-days')||'0',10);btns.forEach(function(o){o.classList.toggle('is-active',o===btn);});var cutoff='';if(days>0){var d=new Date(base.getTime()-days*86400000);cutoff=d.toISOString().slice(0,10);}list.querySelectorAll('li').forEach(function(li){var dt=li.getAttribute('data-date')||'';li.hidden=!!(cutoff&&dt<cutoff);});});});})();</script>`)
	return b.String()
}

// LoadDigest reads digest.json from a rendered site directory.
func LoadDigest(dir string) (Digest, error) {
	return LoadDigestFrom(func(name string) ([]byte, error) {
		return os.ReadFile(filepath.Join(dir, name))
	})
}

func LoadDigestFrom(read SourceReader) (Digest, error) {
	raw, err := read("digest.json")
	if err != nil {
		return Digest{}, fmt.Errorf("read digest.json: %w", err)
	}
	var d Digest
	if err := json.Unmarshal(raw, &d); err != nil {
		return Digest{}, fmt.Errorf("decode digest.json: %w", err)
	}
	return d, nil
}
