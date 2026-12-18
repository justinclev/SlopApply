// Package claims checks a tailored document against the fact bank. Every line
// must cite confirmed facts, and may not say more than they do. It is
// deterministic code: the model cannot talk its way past it.
package claims

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/justinclev/SlopApply/internal/facts"
)

// Line is one line of a resume or cover letter and the facts it rests on.
type Line struct {
	Text  string   `yaml:"text" json:"text"`
	Facts []string `yaml:"facts" json:"facts"`
	Kind  string   `yaml:"kind,omitempty" json:"kind,omitempty"` // "skill" for a skills-list item; "boilerplate" for a greeting or sign-off
	// Section is layout only (summary, experience, skills, ...); it is not checked.
	Section string `yaml:"section,omitempty" json:"section,omitempty"`
}

type Document struct {
	Lines []Line `yaml:"lines" json:"lines"`
}

type Problem struct {
	Line    int    `json:"line"` // 1-based; 0 means the whole document
	Problem string `json:"problem"`
}

type Result struct {
	OK       bool      `json:"ok"`
	Problems []Problem `json:"problems"`
}

type Options struct {
	MaxWords int // 0 means no limit

	// Resume turns on the rules for editing the master resume: every
	// confirmed fact stays, each line keeps most of its original words, and
	// each bullet sits under its own job's heading.
	Resume  bool
	MinKept float64 // share of the original's words a line must keep; 0 means 0.6
	MaxGrow int     // extra words a line may gain over the original; 0 means 8
}

var number = regexp.MustCompile(`\d[\d,]*(?:\.\d+)?`)

// Check returns every problem found; the document passes only if there are none.
func Check(bank facts.Bank, doc Document, opt Options) Result {
	byID := map[string]facts.Fact{}
	for _, f := range bank.Facts {
		byID[f.ID] = f
	}
	var ps []Problem
	add := func(i int, format string, a ...any) {
		ps = append(ps, Problem{Line: i, Problem: fmt.Sprintf(format, a...)})
	}
	if len(doc.Lines) == 0 {
		add(0, "The document has no lines.")
	}
	seen := map[string]int{}
	words := 0
	for n, l := range doc.Lines {
		i := n + 1
		text := strings.TrimSpace(l.Text)
		words += len(strings.Fields(text))
		if text == "" {
			add(i, "The line is empty.")
			continue
		}
		if k := normalize(text); seen[k] != 0 {
			add(i, "Repeats line %d.", seen[k])
		} else {
			seen[k] = i
		}
		if l.Kind == "boilerplate" {
			if len(l.Facts) != 0 || len(strings.Fields(text)) > 12 || number.MatchString(text) {
				add(i, "Boilerplate must be a short greeting or sign-off (12 words at most), with no figures and no facts.")
			}
			continue
		}
		if len(l.Facts) == 0 {
			add(i, "The line cites no fact, so nothing backs it.")
			continue
		}
		var cited []facts.Fact
		valid := true
		for _, id := range l.Facts {
			f, ok := byID[id]
			switch {
			case !ok:
				add(i, "Cites %s, which is not in the fact bank.", id)
				valid = false
			case !f.Confirmed:
				add(i, "Cites %s, which you have not confirmed.", id)
				valid = false
			default:
				cited = append(cited, f)
			}
		}
		if !valid {
			continue
		}
		if l.Kind == "skill" {
			if !skillBacked(text, cited) {
				add(i, "The skill %q is not a confirmed skill fact.", text)
			}
			continue
		}
		backing := backingText(cited)
		for _, num := range number.FindAllString(text, -1) {
			if !strings.Contains(backing, strings.ReplaceAll(num, ",", "")) {
				add(i, "The figure %q is not in the cited facts.", num)
			}
		}
		if employers(cited) > 1 {
			add(i, "Cites facts from different employers, so it may credit the wrong job.")
		}
	}
	if opt.Resume {
		checkResume(byID, bank, doc, opt, add)
	}
	if opt.MaxWords > 0 && words > opt.MaxWords {
		add(0, "The document has %d words; the limit is %d.", words, opt.MaxWords)
	}
	if ps == nil {
		ps = []Problem{}
	}
	return Result{OK: len(ps) == 0, Problems: ps}
}

func normalize(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(s)), " ")
}

func skillBacked(text string, cited []facts.Fact) bool {
	for _, f := range cited {
		if f.Type == "skill" && normalize(f.Text) == normalize(text) {
			return true
		}
	}
	return false
}

// backingText is everything the cited facts say, with thousands separators
// removed, so a figure in the line must appear somewhere in it.
func backingText(cited []facts.Fact) string {
	var sb strings.Builder
	for _, f := range cited {
		for _, s := range []string{f.Text, f.Outcome, f.Metric, f.Employer, f.Title, f.Start, f.End} {
			sb.WriteString(strings.ReplaceAll(s, ",", ""))
			sb.WriteByte(' ')
		}
	}
	return sb.String()
}

func employers(cited []facts.Fact) int {
	set := map[string]bool{}
	for _, f := range cited {
		if f.Employer != "" {
			set[normalize(f.Employer)] = true
		}
	}
	return len(set)
}
