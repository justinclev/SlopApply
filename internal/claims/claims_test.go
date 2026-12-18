package claims

import (
	"strings"
	"testing"

	"github.com/justinclev/SlopApply/internal/facts"
)

var bank = facts.Bank{Facts: []facts.Fact{
	{ID: "F001", Type: "role", Employer: "Acme", Title: "Senior Engineer", Start: "2021-03", End: "present", Text: "Senior Engineer at Acme.", Confirmed: true},
	{ID: "F002", Type: "achievement", Employer: "Acme", Title: "Senior Engineer", Start: "2021-03", Text: "Built the billing service in Go.", Metric: "cut invoice errors by 30%", Confirmed: true},
	{ID: "F003", Type: "skill", Text: "Go", Confirmed: true},
	{ID: "F004", Type: "achievement", Employer: "Globex", Title: "Developer", Start: "2018", Text: "Wrote the import tool.", Confirmed: true},
	{ID: "F005", Type: "skill", Text: "Kubernetes", Confirmed: false},
}}

func problems(r Result) string {
	var s []string
	for _, p := range r.Problems {
		s = append(s, p.Problem)
	}
	return strings.Join(s, " | ")
}

func TestPassesCleanDocument(t *testing.T) {
	r := Check(bank, Document{Lines: []Line{
		{Text: "Built the billing service in Go, cutting invoice errors by 30%.", Facts: []string{"F002"}},
		{Text: "Senior Engineer at Acme since 2021.", Facts: []string{"F001"}},
		{Text: "go", Facts: []string{"F003"}, Kind: "skill"},
	}}, Options{})
	if !r.OK {
		t.Fatal(problems(r))
	}
}

func TestRefusals(t *testing.T) {
	cases := map[string]struct {
		line Line
		want string
	}{
		"no facts":           {Line{Text: "Led a team."}, "cites no fact"},
		"unknown id":         {Line{Text: "x", Facts: []string{"F999"}}, "not in the fact bank"},
		"unconfirmed":        {Line{Text: "Kubernetes", Facts: []string{"F005"}, Kind: "skill"}, "not confirmed"},
		"invented figure":    {Line{Text: "Cut invoice errors by 45%.", Facts: []string{"F002"}}, `"45"`},
		"invented headcount": {Line{Text: "Built the billing service for 200 clients.", Facts: []string{"F002"}}, `"200"`},
		"skill not in bank":  {Line{Text: "Rust", Facts: []string{"F003"}, Kind: "skill"}, "not a confirmed skill"},
		"two employers":      {Line{Text: "Built tools.", Facts: []string{"F002", "F004"}}, "different employers"},
		"empty":              {Line{Text: "  ", Facts: []string{"F001"}}, "empty"},
	}
	for name, c := range cases {
		r := Check(bank, Document{Lines: []Line{c.line}}, Options{})
		if r.OK || !strings.Contains(problems(r), c.want) {
			t.Errorf("%s: want %q, got ok=%v %s", name, c.want, r.OK, problems(r))
		}
	}
}

func TestFigureBackedByDateOrMetricIsAllowed(t *testing.T) {
	r := Check(bank, Document{Lines: []Line{
		{Text: "Senior Engineer, 2021 to present.", Facts: []string{"F001"}},
		{Text: "Cut invoice errors by 30%.", Facts: []string{"F002"}},
	}}, Options{})
	if !r.OK {
		t.Fatal(problems(r))
	}
}

func TestDuplicateAndLength(t *testing.T) {
	l := Line{Text: "Built the billing service in Go.", Facts: []string{"F002"}}
	r := Check(bank, Document{Lines: []Line{l, {Text: "built the  billing service in go.", Facts: []string{"F002"}}}}, Options{})
	if r.OK || !strings.Contains(problems(r), "Repeats line 1") {
		t.Fatalf("duplicate: %s", problems(r))
	}
	r = Check(bank, Document{Lines: []Line{l}}, Options{MaxWords: 3})
	if r.OK || !strings.Contains(problems(r), "limit is 3") {
		t.Fatalf("length: %s", problems(r))
	}
	if r := Check(bank, Document{}, Options{}); r.OK {
		t.Fatal("an empty document must not pass")
	}
}

func TestBoilerplate(t *testing.T) {
	ok := Check(bank, Document{Lines: []Line{{Text: "Dear Hiring Manager,", Kind: "boilerplate"}}}, Options{})
	if !ok.OK {
		t.Fatal(problems(ok))
	}
	for name, l := range map[string]Line{
		"claim hidden in boilerplate": {Text: "I have ten years of Go experience and a great track record with teams.", Kind: "boilerplate"},
		"figure":                      {Text: "Sincerely, 10x Engineer", Kind: "boilerplate"},
		"with facts":                  {Text: "Sincerely,", Kind: "boilerplate", Facts: []string{"F001"}},
	} {
		if r := Check(bank, Document{Lines: []Line{l}}, Options{}); r.OK {
			t.Errorf("%s: should be refused", name)
		}
	}
}
