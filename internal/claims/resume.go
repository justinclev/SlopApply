package claims

import (
	"regexp"
	"strings"

	"github.com/justinclev/SlopApply/internal/facts"
)

var wordRe = regexp.MustCompile(`[a-z0-9#+.]+`)

func wordSet(s string) map[string]bool {
	set := map[string]bool{}
	for _, w := range wordRe.FindAllString(strings.ToLower(s), -1) {
		set[strings.Trim(w, ".")] = true
	}
	delete(set, "")
	return set
}

// checkResume holds the resume to "the master resume with light edits":
// reword and reorder, never drop, never move a bullet to another job.
func checkResume(byID map[string]facts.Fact, bank facts.Bank, doc Document, opt Options, add func(int, string, ...any)) {
	minKept, maxGrow := opt.MinKept, opt.MaxGrow
	if minKept <= 0 {
		minKept = 0.6
	}
	if maxGrow <= 0 {
		maxGrow = 8
	}
	covered := map[string]bool{}
	var head *facts.Fact
	for n, l := range doc.Lines {
		i := n + 1
		if l.Kind == "boilerplate" || len(l.Facts) == 0 {
			continue
		}
		p, ok := byID[l.Facts[0]]
		if !ok || !p.Confirmed {
			continue // already reported
		}
		covered[p.ID] = true
		text := strings.TrimSpace(l.Text)
		low := normalize(text)
		switch {
		case l.Kind == "skill":
			if p.Type != "skill" {
				add(i, "A skill line must lead with a skill fact, but %s is a %s fact.", p.ID, p.Type)
			}
		case l.Kind == "heading":
			if p.Type != "role" && p.Type != "education" {
				add(i, "A heading must lead with a role or education fact, but %s is a %s fact.", p.ID, p.Type)
				continue
			}
			if p.Title != "" && !strings.Contains(low, normalize(p.Title)) {
				add(i, "The heading must name %q (from %s).", p.Title, p.ID)
			}
			if p.Employer != "" && !strings.EqualFold(p.Employer, facts.PersonalProject) && !strings.Contains(low, normalize(p.Employer)) {
				add(i, "The heading must name %q (from %s).", p.Employer, p.ID)
			}
			cp := p
			head = &cp
		default:
			switch p.Type {
			case "role", "education":
				add(i, "%s is a %s fact: it belongs in a heading line (kind: heading), not a bullet.", p.ID, p.Type)
				continue
			case "skill":
				add(i, "%s is a skill fact: it belongs in a skill line (kind: skill).", p.ID)
				continue
			case "achievement":
				if head == nil || normalize(head.Employer) != normalize(p.Employer) || normalize(head.Title) != normalize(p.Title) {
					add(i, "%s belongs under the heading for %s / %s, but this line is not under it.", p.ID, p.Employer, p.Title)
				}
			}
			orig, now := wordSet(p.Text), wordSet(text)
			if len(orig) == 0 {
				continue
			}
			kept := 0
			for w := range orig {
				if now[w] {
					kept++
				}
			}
			if share := float64(kept) / float64(len(orig)); share < minKept {
				add(i, "Too much of %s was rewritten: only %d%% of its words remain (at least %d%% must). Keep its wording and change only what the job needs.", p.ID, int(share*100), int(minKept*100))
			}
			if extra := len(strings.Fields(text)) - len(strings.Fields(p.Text)); extra > maxGrow {
				add(i, "The line is %d words longer than %s (at most %d more). Add a keyword, not a new sentence.", extra, p.ID, maxGrow)
			}
		}
	}
	for _, f := range bank.Facts {
		if !f.Confirmed && !f.Optional {
			// A fact nobody has confirmed cannot be used, and must not be
			// dropped without anyone noticing either.
			add(0, "%s is not confirmed. Confirm it, or mark it optional, before building a resume; otherwise it would be left off silently.", f.ID)
			continue
		}
		if f.Confirmed && !f.Optional && !covered[f.ID] {
			label := f.Text
			if len(label) > 60 {
				label = label[:60] + "..."
			}
			add(0, "%s is missing (%s). Every confirmed fact stays on the resume: reword and reorder, but do not drop.", f.ID, label)
		}
	}
}
