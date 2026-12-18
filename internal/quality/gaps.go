package quality

import (
	"sort"
	"strings"

	"github.com/justinclev/SlopApply/internal/claims"
	"github.com/justinclev/SlopApply/internal/facts"
)

// Term is something the posting asks for, as the posting words it. The model
// reads the posting and proposes the terms; code checks each one really
// appears in the posting, so a term cannot be made up.
type Term struct {
	Term     string   `yaml:"term" json:"term"`
	Aliases  []string `yaml:"aliases,omitempty" json:"aliases,omitempty"` // the same thing in another form: K8s for Kubernetes, or EKS when a fact says EKS
	Required bool     `yaml:"required,omitempty" json:"required"`
}

type GapInput struct {
	Posting string        `yaml:"posting"`
	Terms   []Term        `yaml:"terms"`
	Lines   []claims.Line `yaml:"lines,omitempty"` // the draft, to see which covered terms it uses
}

type TermResult struct {
	Term           string   `json:"term"`
	Required       bool     `json:"required"`
	InPosting      int      `json:"in_posting"`
	PostingWording string   `json:"posting_wording"`    // the form the posting uses most: use this one
	FoundAs        string   `json:"found_as,omitempty"` // the form a fact uses, when it differs
	Facts          []string `json:"facts,omitempty"`
	InDraft        *bool    `json:"in_draft,omitempty"`
}

type GapReport struct {
	Covered     []TermResult `json:"covered"`     // a confirmed fact already shows it
	Unconfirmed []TermResult `json:"unconfirmed"` // only an unconfirmed fact shows it
	Gaps        []TermResult `json:"gaps"`        // no fact shows it: ask the user, never write it in
	Ignored     []string     `json:"ignored"`     // proposed but not in the posting
	NotInDraft  []string     `json:"covered_but_not_in_draft,omitempty"`
}

const maxTerms = 80

func forms(t Term) []string {
	out := []string{strings.TrimSpace(t.Term)}
	for _, a := range t.Aliases {
		if a = strings.TrimSpace(a); a != "" {
			out = append(out, a)
		}
	}
	return out
}

func countAny(text string, fs []string) int {
	n := 0
	for _, f := range fs {
		n += Count(text, f)
	}
	return n
}

// Gaps compares what the posting asks for with what the user's facts show.
func Gaps(bank facts.Bank, in GapInput) GapReport {
	rep := GapReport{Covered: []TermResult{}, Unconfirmed: []TermResult{}, Gaps: []TermResult{}, Ignored: []string{}}
	draft := ""
	for _, l := range in.Lines {
		draft += l.Text + "\n"
	}
	seen := map[string]bool{}
	for n, t := range in.Terms {
		key := strings.ToLower(strings.TrimSpace(t.Term))
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		if n >= maxTerms {
			rep.Ignored = append(rep.Ignored, t.Term+" (too many terms; the first "+itoa(maxTerms)+" are checked)")
			continue
		}
		fs := forms(t)
		best, bestN, total := fs[0], 0, 0
		for _, f := range fs {
			c := Count(in.Posting, f)
			total += c
			if c > bestN {
				best, bestN = f, c
			}
		}
		if total == 0 {
			rep.Ignored = append(rep.Ignored, t.Term)
			continue
		}
		r := TermResult{Term: t.Term, Required: t.Required, InPosting: total, PostingWording: best}
		var confirmed, other []string
		for _, f := range bank.Facts {
			if countAny(f.Text+" "+f.Title, fs) > 0 {
				if f.Confirmed && r.FoundAs == "" {
					for _, form := range fs {
						if Count(f.Text+" "+f.Title, form) > 0 && !strings.EqualFold(form, best) {
							r.FoundAs = form
							break
						}
					}
				}
				if f.Confirmed {
					confirmed = append(confirmed, f.ID)
				} else {
					other = append(other, f.ID)
				}
			}
		}
		switch {
		case len(confirmed) > 0:
			r.Facts = confirmed
			if len(in.Lines) > 0 {
				used := countAny(draft, fs) > 0
				r.InDraft = &used
				if !used {
					rep.NotInDraft = append(rep.NotInDraft, t.Term)
				}
			}
			rep.Covered = append(rep.Covered, r)
		case len(other) > 0:
			r.Facts = other
			rep.Unconfirmed = append(rep.Unconfirmed, r)
		default:
			rep.Gaps = append(rep.Gaps, r)
		}
	}
	order := func(rs []TermResult) {
		sort.SliceStable(rs, func(i, j int) bool {
			if rs[i].Required != rs[j].Required {
				return rs[i].Required
			}
			return rs[i].InPosting > rs[j].InPosting
		})
	}
	order(rep.Covered)
	order(rep.Unconfirmed)
	order(rep.Gaps)
	return rep
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for ; n > 0; n /= 10 {
		s = string(rune('0'+n%10)) + s
	}
	return s
}
