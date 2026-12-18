package quality

import (
	"strings"

	"github.com/justinclev/SlopApply/internal/claims"
	"github.com/justinclev/SlopApply/internal/facts"
)

type SignalsInput struct {
	Posting string        `yaml:"posting"`
	Lines   []claims.Line `yaml:"lines"`
}

type Copied struct {
	Line  int    `json:"line"`
	Words int    `json:"words"`
	Text  string `json:"text"`
}

type FirstScreen struct {
	Summary string   `json:"summary"`
	Latest  string   `json:"latest_role"`
	Bullets []string `json:"top_bullets"`
}

type Signals struct {
	Copied      []Copied     `json:"copied_from_posting"`
	FirstScreen *FirstScreen `json:"first_screen,omitempty"`
	Words       int          `json:"words"`
	HalfPage    *bool        `json:"within_half_page,omitempty"` // cover letter only
}

// CopyRun is how many words in a row, taken from the posting and not from the
// user's facts, make a line read as copied.
const CopyRun = 5

// HalfPageWords is the body length of about half a page.
const HalfPageWords = 240

func grams(ws []string, n int) map[string]bool {
	m := map[string]bool{}
	for i := 0; i+n <= len(ws); i++ {
		m[strings.Join(ws[i:i+n], " ")] = true
	}
	return m
}

// ComputeSignals measures what a model reviewer would otherwise guess at:
// whether a line carries a run of words from the posting that is not in its
// own facts, what the first screen of the resume shows, and how long it is.
func ComputeSignals(mode string, bank facts.Bank, in SignalsInput) Signals {
	s := Signals{Copied: []Copied{}}
	post := grams(words(in.Posting), CopyRun)
	byID := map[string]facts.Fact{}
	for _, f := range bank.Facts {
		byID[f.ID] = f
	}
	for i, l := range in.Lines {
		if l.Kind != "boilerplate" {
			s.Words += len(words(l.Text))
		}
		if l.Kind == "boilerplate" || l.Kind == "heading" || l.Kind == "skill" {
			continue
		}
		var src strings.Builder
		for _, id := range l.Facts {
			src.WriteString(byID[id].Text + " ")
		}
		own := grams(words(src.String()), CopyRun)
		lw := words(l.Text)
		run, best, bestAt := 0, 0, 0
		for j := 0; j+CopyRun <= len(lw); j++ {
			g := strings.Join(lw[j:j+CopyRun], " ")
			if post[g] && !own[g] {
				run++
				if run > best {
					best, bestAt = run, j+CopyRun-1
				}
			} else {
				run = 0
			}
		}
		if best > 0 {
			n := best + CopyRun - 1
			s.Copied = append(s.Copied, Copied{i + 1, n, strings.Join(lw[bestAt-n+1:bestAt+1], " ")})
		}
	}
	if mode == "cover" {
		ok := s.Words <= HalfPageWords
		s.HalfPage = &ok
		return s
	}
	fs := &FirstScreen{Bullets: []string{}}
	inFirst := false
	for _, l := range in.Lines {
		switch {
		case l.Section == "summary" && fs.Summary == "":
			fs.Summary = l.Text
		case l.Kind == "heading" && l.Section == "experience" && fs.Latest == "":
			fs.Latest, inFirst = l.Text, true
		case l.Kind == "heading" && inFirst:
			inFirst = false
		case inFirst && l.Kind == "" && len(fs.Bullets) < 3:
			fs.Bullets = append(fs.Bullets, l.Text)
		}
	}
	s.FirstScreen = fs
	return s
}
