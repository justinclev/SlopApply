// Package quality holds the code that judges resume quality without a model:
// which posting terms the facts cover, which facts are thin, how a reviewer's
// scores add up, and whether a draft copied the posting. Nothing here names a
// company, a technology or a skill: terms come from the posting and the
// user's own facts.
package quality

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

func isWord(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

func lastRune(s string) rune {
	r, _ := utf8.DecodeLastRuneInString(s)
	return r
}

func firstRune(s string) rune {
	r, _ := utf8.DecodeRuneInString(s)
	return r
}

// Count returns how many times term appears in text as a whole term, not
// inside a longer word. Matching ignores case, except for terms of one or two
// letters (such as "Go" or "C"), which must match exactly so that the word
// "go" in a sentence is not read as a language. A plain "C" does not match
// "C++" and "Java" does not match "JavaScript".
func Count(text, term string) int {
	term = strings.TrimSpace(term)
	if term == "" {
		return 0
	}
	t, tt := text, term
	if utf8.RuneCountInString(term) > 2 {
		t, tt = strings.ToLower(text), strings.ToLower(term)
	}
	n := 0
	for i := 0; i < len(t); {
		j := strings.Index(t[i:], tt)
		if j < 0 {
			break
		}
		s, e := i+j, i+j+len(tt)
		i = e
		if s > 0 && isWord(lastRune(t[:s])) {
			continue
		}
		if e < len(t) {
			next := firstRune(t[e:])
			if isWord(next) {
				continue
			}
			if (next == '+' || next == '#') && !strings.ContainsRune("+#", lastRune(tt)) {
				continue
			}
		}
		n++
	}
	return n
}

// words splits text into lowercase comparison words.
func words(s string) []string {
	f := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !isWord(r) && !strings.ContainsRune("+#./-'", r)
	})
	out := f[:0]
	for _, w := range f {
		if w = strings.Trim(w, ".-/'"); w != "" {
			out = append(out, w)
		}
	}
	return out
}
