// Package fit works out, from a job description and the user's own confirmed
// skills, how well a posting matches and what to be careful about.
package fit

import (
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/justinclev/SlopApply/internal/boards"
	"github.com/justinclev/SlopApply/internal/facts"
	"github.com/justinclev/SlopApply/internal/jobs"
)

// Row is one job with what is worked out about it.
type Row struct {
	boards.Posting
	Matched  []string `json:"matched_skills"` // your skills the description mentions
	Warnings []string `json:"warnings"`
	Fit      string   `json:"fit"`
	Already  string   `json:"already,omitempty"` // the state of this job if it was added before
}

// skillTerms splits skill facts such as "AWS (EKS, ECS, S3)" into the words to
// look for in a description: AWS, EKS, ECS, S3. They come from the user's own
// confirmed skill facts, never from a built-in list.
func skillTerms(dir string) []string {
	b, _, err := facts.Load(dir)
	if err != nil {
		return nil
	}
	split := regexp.MustCompile(`\s*[/(),]\s*`)
	seen := map[string]bool{}
	var out []string
	for _, f := range b.Facts {
		if f.Type != "skill" || !f.Confirmed {
			continue
		}
		for _, t := range split.Split(f.Text, -1) {
			t = strings.TrimSpace(t)
			if len(t) >= 2 && !seen[strings.ToLower(t)] {
				seen[strings.ToLower(t)] = true
				out = append(out, t)
			}
		}
	}
	return out
}

var intermediary = regexp.MustCompile(`(?i)\b(staffing|recruit\w*|talent|jobgether|consult\w*|solutions)\b`)

func Assess(dir string, postings []boards.Posting) []Row {
	terms := skillTerms(dir)
	rows := make([]Row, 0, len(postings))
	for _, p := range postings {
		r := Row{Posting: p}
		for _, u := range []string{p.URL, p.ApplyURL} {
			if j, ok := jobs.Known(dir, u); ok {
				r.Already = j.Status
				r.Warnings = append(r.Warnings, "already in your list: "+j.Status)
				break
			}
		}
		for _, t := range terms {
			if boards.Match(boards.Posting{Title: p.Description}, []string{strings.ToLower(t)}) {
				r.Matched = append(r.Matched, t)
			}
		}
		if p.Pay == "" {
			r.Warnings = append(r.Warnings, "pay unknown")
		}
		if t, err := time.Parse(time.RFC3339, p.Posted); err == nil && time.Since(t) > 60*24*time.Hour {
			r.Warnings = append(r.Warnings, "posted over 60 days ago")
		} else if d, err := time.Parse("2006-01-02", p.Posted); err == nil && time.Since(d) > 60*24*time.Hour {
			r.Warnings = append(r.Warnings, "posted over 60 days ago")
		}
		if intermediary.MatchString(p.Company) {
			r.Warnings = append(r.Warnings, "may be a recruiting intermediary, not the employer")
		}
		if len(terms) > 0 && p.Description != "" {
			r.Fit = "mentions " + itoa(len(r.Matched)) + " of your " + itoa(len(terms)) + " skills"
		} else {
			r.Fit = "fit unknown (no description or no skills saved)"
		}
		rows = append(rows, r)
	}
	// most skills mentioned first; the order is otherwise the search's
	sort.SliceStable(rows, func(i, j int) bool { return len(rows[i].Matched) > len(rows[j].Matched) })
	return rows
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var d []byte
	for ; n > 0; n /= 10 {
		d = append([]byte{byte('0' + n%10)}, d...)
	}
	return string(d)
}
