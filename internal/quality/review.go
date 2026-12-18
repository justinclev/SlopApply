package quality

import (
	"fmt"
	"slices"
	"strings"
)

// Reviewer dimensions. Each is scored 0 (a real problem), 1 (adequate, could
// be better) or 2 (good). The total and the verdict are computed here, never
// by the reviewer: a model asked to "judge overall" drifts and flatters.
var (
	ResumeDims = []string{"support", "keywords", "first_screen", "impact", "concision", "authenticity"}
	CoverDims  = []string{"support", "relevance", "concision", "authenticity"}
)

type Comment struct {
	Line      int    `yaml:"line" json:"line"`
	Dimension string `yaml:"dimension" json:"dimension"`
	Blocking  bool   `yaml:"blocking" json:"blocking"`
	Issue     string `yaml:"issue" json:"issue"`
}

type Review struct {
	Scores   map[string]int `yaml:"scores" json:"scores"`
	Comments []Comment      `yaml:"comments" json:"comments"`
}

type Verdict struct {
	Valid    bool      `json:"valid"`
	Problems []string  `json:"problems"`
	Ready    bool      `json:"ready"`
	Total    int       `json:"total"`
	Max      int       `json:"max"`
	Weak     []string  `json:"weak_dimensions"` // scored below 2
	Blocking []Comment `json:"blocking"`
}

func Dims(mode string) []string {
	if mode == "cover" {
		return CoverDims
	}
	return ResumeDims
}

// Score checks a reviewer's answer is complete and backed by evidence, then
// adds it up. Ready needs no blocking comment and no dimension at 0. A score
// below 2 must come with a comment in that dimension, so every mark down
// points at a line, and a support score of 0 must come with a blocking one.
// A doubt that is only the user's call (support 1, no block) is shown to the
// user with the draft, not held back.
func Score(mode string, r Review) Verdict {
	dims := Dims(mode)
	v := Verdict{Problems: []string{}, Weak: []string{}, Blocking: []Comment{}, Max: 2 * len(dims)}
	for _, d := range dims {
		s, ok := r.Scores[d]
		switch {
		case !ok:
			v.Problems = append(v.Problems, "Missing a score for "+d+".")
		case s < 0 || s > 2:
			v.Problems = append(v.Problems, fmt.Sprintf("The score for %s is %d; it must be 0, 1 or 2.", d, s))
		}
	}
	for d := range r.Scores {
		if !slices.Contains(dims, d) {
			v.Problems = append(v.Problems, "Unknown dimension "+d+". Use: "+strings.Join(dims, ", ")+".")
		}
	}
	for i, c := range r.Comments {
		switch {
		case !slices.Contains(dims, c.Dimension):
			v.Problems = append(v.Problems, fmt.Sprintf("Comment %d needs a dimension from: %s.", i+1, strings.Join(dims, ", ")))
		case strings.TrimSpace(c.Issue) == "":
			v.Problems = append(v.Problems, fmt.Sprintf("Comment %d has no issue text.", i+1))
		case c.Line < 0:
			v.Problems = append(v.Problems, fmt.Sprintf("Comment %d has a negative line.", i+1))
		}
	}
	if len(v.Problems) > 0 {
		return v
	}
	for _, d := range dims {
		s := r.Scores[d]
		v.Total += s
		if s < 2 {
			v.Weak = append(v.Weak, d)
			found := false
			for _, c := range r.Comments {
				found = found || c.Dimension == d
			}
			if !found {
				v.Problems = append(v.Problems, fmt.Sprintf("%s is scored %d but has no comment saying which line and why.", d, s))
			}
		}
	}
	for _, c := range r.Comments {
		if c.Blocking {
			v.Blocking = append(v.Blocking, c)
		}
	}
	if len(v.Problems) > 0 {
		return v
	}
	v.Valid = true
	if r.Scores["support"] == 0 && len(v.Blocking) == 0 {
		v.Problems = append(v.Problems, "support is scored 0, so at least one comment must be blocking.")
		v.Valid = false
		return v
	}
	v.Ready = len(v.Blocking) == 0 && !slices.ContainsFunc(dims, func(d string) bool { return r.Scores[d] == 0 })
	return v
}
