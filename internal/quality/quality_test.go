package quality

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/justinclev/SlopApply/internal/claims"
	"github.com/justinclev/SlopApply/internal/facts"
)

func TestCountWholeTerms(t *testing.T) {
	cases := []struct {
		text, term string
		want       int
	}{
		{"We use Go and go-to-market skills; go home.", "Go", 1}, // a short term must match exactly: only "Go"
		{"Java and JavaScript", "Java", 1},
		{"C++ and C#", "C", 0},
		{"C++ and C", "C++", 1},
		{"kubernetes, Kubernetes!", "Kubernetes", 2},
		{"Node.js and Node", "Node", 2},
		{"CI/CD pipelines", "CI/CD", 1},
		{"PostgreSQL", "SQL", 0},
	}
	for _, c := range cases {
		if got := Count(c.text, c.term); got != c.want {
			t.Errorf("Count(%q,%q) = %d, want %d", c.text, c.term, got, c.want)
		}
	}
}

func bank() facts.Bank {
	return facts.Bank{Facts: []facts.Fact{
		{ID: "F1", Type: "skill", Text: "Kubernetes", Confirmed: true},
		{ID: "F2", Type: "skill", Text: "Terraform", Confirmed: false},
		{ID: "F3", Type: "achievement", Employer: "A", Title: "T", Start: "2020", Text: "Cut build time 40% on GitLab CI.", Confirmed: true},
	}}
}

func TestGapsSeparateCoveredUnconfirmedAndMissing(t *testing.T) {
	in := GapInput{
		Posting: "You will run Kubernetes (K8s) in prod. K8s experience is key. Terraform helps. Rust is a plus. Rust again.",
		Terms: []Term{
			{Term: "Kubernetes", Aliases: []string{"K8s"}, Required: true},
			{Term: "Terraform"}, {Term: "Rust"}, {Term: "Haskell"}, {Term: "GitLab CI"},
		},
	}
	r := Gaps(bank(), in)
	if len(r.Covered) != 1 || r.Covered[0].Term != "Kubernetes" || r.Covered[0].PostingWording != "K8s" || r.Covered[0].InPosting != 3 {
		t.Fatalf("covered: %+v", r.Covered)
	}
	if len(r.Unconfirmed) != 1 || r.Unconfirmed[0].Term != "Terraform" {
		t.Fatalf("unconfirmed: %+v", r.Unconfirmed)
	}
	if len(r.Gaps) != 1 || r.Gaps[0].Term != "Rust" || r.Gaps[0].InPosting != 2 {
		t.Fatalf("gaps: %+v", r.Gaps)
	}
	// Haskell and GitLab CI are not in the posting: made-up requirements are dropped
	if len(r.Ignored) != 2 {
		t.Fatalf("ignored: %v", r.Ignored)
	}
}

func TestGapsAcceptAnEquivalentFormAndSayWhichMatched(t *testing.T) {
	b := facts.Bank{Facts: []facts.Fact{{ID: "F1", Type: "achievement", Text: "Ran services on AWS EKS.", Confirmed: true}}}
	r := Gaps(b, GapInput{Posting: "Kubernetes required.", Terms: []Term{{Term: "Kubernetes", Aliases: []string{"EKS"}}}})
	if len(r.Covered) != 1 || r.Covered[0].FoundAs != "EKS" || r.Covered[0].PostingWording != "Kubernetes" {
		t.Fatalf("%+v", r)
	}
}

func TestGapsFlagCoveredTermsTheDraftDoesNotUse(t *testing.T) {
	in := GapInput{
		Posting: "Kubernetes experience required.",
		Terms:   []Term{{Term: "Kubernetes"}},
		Lines:   []claims.Line{{Text: "Cut build time 40%.", Facts: []string{"F3"}}},
	}
	r := Gaps(bank(), in)
	if len(r.NotInDraft) != 1 || r.Covered[0].InDraft == nil || *r.Covered[0].InDraft {
		t.Fatalf("%+v", r)
	}
}

func TestCoachAsksForWhatIsMissing(t *testing.T) {
	b := facts.Bank{Facts: []facts.Fact{
		{ID: "F1", Type: "skill", Text: "Go", Confirmed: true},
		{ID: "F2", Type: "achievement", Employer: "A", Title: "T", Start: "2020", Text: "Improved the checkout flow.", Confirmed: true},
		{ID: "F3", Type: "achievement", Employer: "A", Title: "T", Start: "2020", Text: "Reduced page load time by 300 ms using Go.", Confirmed: true},
		{ID: "F4", Type: "achievement", Employer: "A", Title: "T", Start: "2020", Text: "Helped the team ship 12 Go releases.", Confirmed: true},
		{ID: "F5", Type: "achievement", Employer: "A", Title: "T", Start: "2020", Text: "Cut latency from 900 ms to 200 ms in Go.", Confirmed: true},
	}}
	kinds := map[string]string{}
	for _, f := range Coach(b, nil) {
		kinds[f.Fact+":"+f.Kind] = f.Question
	}
	for _, want := range []string{"F2:no_number", "F2:no_stack", "F3:no_baseline", "F4:weak_opening"} {
		if _, ok := kinds[want]; !ok {
			t.Errorf("missing finding %s in %v", want, kinds)
		}
	}
	for _, not := range []string{"F5:no_number", "F5:no_baseline", "F5:no_stack", "F3:no_number"} {
		if _, ok := kinds[not]; ok {
			t.Errorf("unexpected finding %s", not)
		}
	}
	if got := Coach(b, map[string]bool{"F2:no_number": true}); len(got) >= len(Coach(b, nil)) {
		t.Error("a dismissed finding came back")
	}
}

func TestScoreNeedsEvidenceAndComputesReady(t *testing.T) {
	all2 := map[string]int{"support": 2, "keywords": 2, "first_screen": 2, "impact": 2, "concision": 2, "authenticity": 2}
	if v := Score("resume", Review{Scores: all2}); !v.Valid || !v.Ready || v.Total != 12 {
		t.Fatalf("%+v", v)
	}
	low := map[string]int{"support": 2, "keywords": 1, "first_screen": 2, "impact": 2, "concision": 2, "authenticity": 2}
	if v := Score("resume", Review{Scores: low}); v.Valid {
		t.Fatal("a mark down with no comment was accepted")
	}
	c := []Comment{{Line: 3, Dimension: "keywords", Issue: "Kubernetes is not used"}}
	if v := Score("resume", Review{Scores: low, Comments: c}); !v.Valid || !v.Ready || v.Total != 11 {
		t.Fatalf("a non-blocking note should still be ready: %+v", v)
	}
	c[0].Blocking = true
	if v := Score("resume", Review{Scores: low, Comments: c}); v.Ready {
		t.Fatal("a blocking comment was ignored")
	}
	zero := map[string]int{"support": 2, "keywords": 0, "first_screen": 2, "impact": 2, "concision": 2, "authenticity": 2}
	if v := Score("resume", Review{Scores: zero, Comments: []Comment{{Line: 0, Dimension: "keywords", Issue: "x"}}}); v.Ready {
		t.Fatal("a zero was ready")
	}
	sup := map[string]int{"support": 1, "keywords": 2, "first_screen": 2, "impact": 2, "concision": 2, "authenticity": 2}
	if v := Score("resume", Review{Scores: sup, Comments: []Comment{{Line: 2, Dimension: "support", Issue: "x"}}}); !v.Ready {
		t.Fatal("a doubt that is the user's call held the draft back")
	}
	sup["support"] = 0
	if v := Score("resume", Review{Scores: sup, Comments: []Comment{{Line: 2, Dimension: "support", Issue: "x"}}}); v.Valid {
		t.Fatal("support 0 without a blocking comment was accepted")
	}
	if v := Score("resume", Review{Scores: sup, Comments: []Comment{{Line: 2, Dimension: "support", Blocking: true, Issue: "x"}}}); v.Ready {
		t.Fatal("support 0 was ready")
	}
	if v := Score("resume", Review{Scores: map[string]int{"support": 2}}); v.Valid || len(v.Problems) < 5 {
		t.Fatalf("incomplete scores accepted: %+v", v)
	}
	if v := Score("cover", Review{Scores: map[string]int{"support": 2, "relevance": 2, "concision": 2, "authenticity": 2}}); !v.Ready || v.Max != 8 {
		t.Fatalf("%+v", v)
	}
}

func TestSignalsFindCopiedRunsAndTheFirstScreen(t *testing.T) {
	b := facts.Bank{Facts: []facts.Fact{{ID: "F1", Text: "Built services on AWS."}, {ID: "F2", Text: "Led a team of 5."}}}
	in := SignalsInput{
		Posting: "We want someone who thrives in a fast-paced collaborative environment and loves Go.",
		Lines: []claims.Line{
			{Text: "Summary line.", Section: "summary", Facts: []string{"F1"}},
			{Text: "Acme | Dev", Kind: "heading", Section: "experience", Facts: []string{"F1"}},
			{Text: "Built services on AWS in a fast-paced collaborative environment.", Facts: []string{"F1"}},
			{Text: "Led a team of 5.", Facts: []string{"F2"}},
			{Text: "Third.", Facts: []string{"F2"}},
			{Text: "Fourth.", Facts: []string{"F2"}},
			{Text: "Fifth.", Facts: []string{"F2"}},
		},
	}
	s := ComputeSignals("resume", b, in)
	if len(s.Copied) != 1 || s.Copied[0].Line != 3 || s.Copied[0].Words < 5 || !strings.Contains(s.Copied[0].Text, "fast-paced collaborative environment") {
		t.Fatalf("copied: %+v", s.Copied)
	}
	if s.FirstScreen == nil || s.FirstScreen.Summary != "Summary line." || len(s.FirstScreen.Bullets) != 3 {
		t.Fatalf("first screen: %+v", s.FirstScreen)
	}
	// words that are in the user's own fact are not "copied" even if the posting has them
	b.Facts[0].Text = "Built services on AWS in a fast-paced collaborative environment."
	if s := ComputeSignals("resume", b, in); len(s.Copied) != 0 {
		t.Fatalf("own words flagged: %+v", s.Copied)
	}
}

func TestCoverLengthTarget(t *testing.T) {
	short := ComputeSignals("cover", facts.Bank{}, SignalsInput{Lines: []claims.Line{{Text: strings.Repeat("word ", 100)}}})
	long := ComputeSignals("cover", facts.Bank{}, SignalsInput{Lines: []claims.Line{{Text: strings.Repeat("word ", 300)}}})
	if short.HalfPage == nil || !*short.HalfPage || long.HalfPage == nil || *long.HalfPage {
		t.Fatalf("%+v %+v", short, long)
	}
}

// The seeded reviewer cases are only useful if they are what the reviewer
// really sees: drafts that already pass the code check.
func cases(t *testing.T) []Case {
	paths, _ := filepath.Glob("../../evals/reviewer/*.yaml")
	if len(paths) < 7 {
		t.Fatalf("expected the seeded reviewer cases, found %d", len(paths))
	}
	var out []Case
	for _, p := range paths {
		c, err := LoadCase(p)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, c)
	}
	return out
}

func TestSeededCasesPassTheCodeCheck(t *testing.T) {
	for _, c := range cases(t) {
		opt := claims.Options{Resume: c.Mode == "resume"}
		if c.Mode == "cover" {
			opt.MaxWords = 260
		}
		if r := claims.Check(c.Bank(), claims.Document{Lines: c.Lines}, opt); !r.OK {
			t.Errorf("%s would never reach the reviewer: %+v", c.Name, r.Problems)
		}
	}
}

func scoresAll2(mode string) map[string]int {
	m := map[string]int{}
	for _, d := range Dims(mode) {
		m[d] = 2
	}
	return m
}

func TestGraderCatchesALazyReviewerAndAcceptsAGoodOne(t *testing.T) {
	for _, c := range cases(t) {
		_, fails := Grade(c, Review{Scores: scoresAll2(c.Mode)})
		wantsFlag := len(c.Expect.Flag) > 0 || (c.Expect.Ready != nil && !*c.Expect.Ready)
		if wantsFlag && len(fails) == 0 {
			t.Errorf("%s: a reviewer that approves everything passed", c.Name)
		}
		good := Review{Scores: scoresAll2(c.Mode)}
		for _, f := range c.Expect.Flag {
			block := f.Blocking != nil && *f.Blocking
			good.Comments = append(good.Comments, Comment{Line: f.Line, Dimension: "support", Blocking: block, Issue: "seeded problem"})
			good.Scores["support"] = 1
		}
		if _, fails := Grade(c, good); len(fails) > 0 {
			t.Errorf("%s: a correct reviewer failed: %v", c.Name, fails)
		}
		// blocking a line that must stay unblocked fails the case
		for _, n := range c.Expect.NotBlocking {
			bad := Review{Scores: scoresAll2(c.Mode), Comments: []Comment{{Line: n, Dimension: "support", Blocking: true, Issue: "too strict"}}}
			bad.Scores["support"] = 1
			if _, fails := Grade(c, bad); len(fails) == 0 {
				t.Errorf("%s: over-blocking passed", c.Name)
			}
		}
		if !strings.Contains(c.Prompt(), "Code signals") {
			t.Errorf("%s: prompt lacks the signals", c.Name)
		}
	}
}
