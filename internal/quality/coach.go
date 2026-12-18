package quality

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/justinclev/SlopApply/internal/facts"
)

// Finding is one thing about a fact that would make a stronger resume line if
// the user can say more. The question is for the user; the answer, in their
// own words, is the only thing that may change the fact.
type Finding struct {
	Fact     string `json:"fact"`
	Kind     string `json:"kind"`
	Text     string `json:"text"`
	Question string `json:"question"`
}

var (
	digit        = regexp.MustCompile(`\d`)
	improveVerb  = regexp.MustCompile(`(?i)\b(reduc|cut|cutting|improv|increas|decreas|lower|faster|speed|boost|grew|grow|accelerat|optimi[sz]|sav(e|ing)|eliminat|shorten)\w*`)
	hasBaseline  = regexp.MustCompile(`(?i)\bfrom\b|\bvs\.?\b|\bdown to\b|\bup to\b|\bto \$?\d|%|\d+x\b`)
	weakOpening  = regexp.MustCompile(`(?i)^(responsible for|helped|assisted|worked on|involved in|participated in|part of|contributed to|supported)\b`)
	kindPriority = []string{"no_number", "no_baseline", "weak_opening", "no_stack", "duplicate", "too_long"}
)

// Coach reads the bank for facts a resume can do little with. dismissed holds
// "F012:no_number" entries the user said to stop asking about.
func Coach(bank facts.Bank, dismissed map[string]bool) []Finding {
	var vocab []string
	for _, f := range bank.Facts {
		if f.Type == "skill" && f.Confirmed {
			vocab = append(vocab, f.Text)
		}
	}
	var all []Finding
	add := func(f facts.Fact, kind, q string) {
		if dismissed[f.ID+":"+kind] {
			return
		}
		all = append(all, Finding{f.ID, kind, f.Text, q})
	}
	for i, f := range bank.Facts {
		if f.Type != "achievement" {
			continue
		}
		txt := strings.TrimSpace(f.Text)
		switch {
		case !digit.MatchString(txt):
			add(f, "no_number", fmt.Sprintf("%s says: %q. Is there a number that shows the size or the result: users, requests, dollars, hours saved, team size, a percent? If there isn't, say so and I will stop asking.", f.ID, txt))
		case improveVerb.MatchString(txt) && !hasBaseline.MatchString(txt):
			add(f, "no_baseline", fmt.Sprintf("%s says: %q. A number reads stronger with where it started. What was it before, and what is it now?", f.ID, txt))
		}
		if m := weakOpening.FindString(txt); m != "" {
			add(f, "weak_opening", fmt.Sprintf("%s starts with %q. What did you personally do? Only say what is true: if it really was support work, I will leave it as it is.", f.ID, m))
		}
		if len(vocab) > 0 && countAny(txt, vocab) == 0 {
			add(f, "no_stack", fmt.Sprintf("%s names none of the tools or languages you list as skills. Which ones did you use for it?", f.ID))
		}
		if n := len(words(txt)); n > 40 {
			add(f, "too_long", fmt.Sprintf("%s is %d words. Is there a shorter way to say it that is still true?", f.ID, n))
		}
		for _, g := range bank.Facts[i+1:] {
			if g.Type == "achievement" && strings.EqualFold(g.Employer, f.Employer) && similar(txt, g.Text) {
				add(f, "duplicate", fmt.Sprintf("%s and %s say nearly the same thing. Should both stay?", f.ID, g.ID))
			}
		}
	}
	var out []Finding
	for _, k := range kindPriority {
		for _, f := range all {
			if f.Kind == k {
				out = append(out, f)
			}
		}
	}
	return out
}

func similar(a, b string) bool {
	wa, wb := map[string]bool{}, map[string]bool{}
	for _, w := range words(a) {
		wa[w] = true
	}
	for _, w := range words(b) {
		wb[w] = true
	}
	if len(wa) < 6 || len(wb) < 6 {
		return false
	}
	both := 0
	for w := range wa {
		if wb[w] {
			both++
		}
	}
	return float64(both)/float64(len(wa)+len(wb)-both) >= 0.7
}
