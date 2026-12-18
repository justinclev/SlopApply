package claims

import (
	"strings"
	"testing"

	"github.com/justinclev/SlopApply/internal/facts"
)

// A small master resume: summary, two jobs, one project, skills, education.
var master = facts.Bank{Facts: []facts.Fact{
	{ID: "S1", Type: "summary", Text: "Senior engineer with 12+ years building distributed systems in healthcare and financial services.", Confirmed: true},
	{ID: "R1", Type: "role", Employer: "Acme", Title: "Senior Engineer", Start: "2019-11", End: "present", Text: "Senior Engineer at Acme.", Confirmed: true},
	{ID: "A1", Type: "achievement", Employer: "Acme", Title: "Senior Engineer", Start: "2019-11", Text: "Architected a platform of 21+ microservices on AWS that distributes 500K+ documents a month.", Confirmed: true},
	{ID: "A2", Type: "achievement", Employer: "Acme", Title: "Senior Engineer", Start: "2019-11", Text: "Cut build times 60% (5 minutes to 2) while moving workloads to AWS EKS with GitLab CI.", Confirmed: true},
	{ID: "R2", Type: "role", Employer: "Steritech", Title: "Software Engineer", Start: "2014-02", End: "2015-03", Text: "Software Engineer building internal tools.", Confirmed: true},
	{ID: "A3", Type: "achievement", Employer: "Steritech", Title: "Software Engineer", Start: "2014-02", Text: "Turned an 8-hour manual process into a sub-10-second one with a C# parser.", Confirmed: true},
	{ID: "P1", Type: "role", Employer: "Personal Project", Title: "Tradesman — Crypto Trading Platform (Python)", Start: "2024", Text: "Crypto trading platform.", Confirmed: true},
	{ID: "A4", Type: "achievement", Employer: "Personal Project", Title: "Tradesman — Crypto Trading Platform (Python)", Start: "2024", Text: "Built a platform that runs one strategy codebase unchanged in backtest and live modes.", Confirmed: true},
	{ID: "K1", Type: "skill", Text: "Go", Confirmed: true},
	{ID: "K2", Type: "skill", Text: "Kubernetes", Confirmed: true},
	{ID: "O1", Type: "other", Text: "Optional side note.", Confirmed: true, Optional: true},
}}

func full() []Line {
	return []Line{
		{Text: "Senior engineer with 12+ years building distributed systems in healthcare and financial services.", Facts: []string{"S1"}, Section: "summary"},
		{Text: "Kubernetes", Facts: []string{"K2"}, Kind: "skill"},
		{Text: "Go", Facts: []string{"K1"}, Kind: "skill"},
		{Text: "Acme | Senior Engineer | 2019 – Present", Facts: []string{"R1"}, Kind: "heading"},
		{Text: "Cut build times 60% (5 minutes to 2) while moving workloads to AWS EKS with GitLab CI.", Facts: []string{"A2"}},
		{Text: "Architected a platform of 21+ microservices on AWS that distributes 500K+ documents a month.", Facts: []string{"A1"}},
		{Text: "Steritech | Software Engineer | 2014 – 2015", Facts: []string{"R2"}, Kind: "heading"},
		{Text: "Turned an 8-hour manual process into a sub-10-second one with a C# parser.", Facts: []string{"A3"}},
		{Text: "Tradesman — Crypto Trading Platform (Python)", Facts: []string{"P1"}, Kind: "heading"},
		{Text: "Built a platform that runs one strategy codebase unchanged in backtest and live modes.", Facts: []string{"A4"}},
	}
}

func check(lines []Line) Result {
	return Check(master, Document{Lines: lines}, Options{Resume: true})
}

func TestResumeKeepingEverythingPasses(t *testing.T) {
	if r := check(full()); !r.OK {
		t.Fatal(problems(r)) // reordered skills and bullets are fine
	}
}

func TestResumeLightKeywordEditPasses(t *testing.T) {
	l := full()
	l[5].Text = "Architected a platform of 21+ distributed microservices on AWS that distributes 500K+ documents a month."
	if r := check(l); !r.OK {
		t.Fatal(problems(r))
	}
}

// The failure that prompted this mode: a job and projects silently dropped.
func TestResumeDroppingAJobOrProjectFails(t *testing.T) {
	l := full()
	dropped := append(append([]Line{}, l[:6]...), l[6:]...)
	dropped = append(dropped[:6:6], dropped[10:]...) // remove Steritech and Tradesman blocks
	r := check(dropped)
	for _, id := range []string{"R2", "A3", "P1", "A4"} {
		if !strings.Contains(problems(r), id+" is missing") {
			t.Errorf("dropping %s was not caught: %s", id, problems(r))
		}
	}
	// optional facts may be left off, and are not reported
	if strings.Contains(problems(r), "O1 is missing") {
		t.Error("an optional fact was demanded")
	}
}

func TestResumeRewritingTooMuchFails(t *testing.T) {
	l := full()
	l[0].Text = "Go engineer and technical lead who architected production platforms on AWS."
	r := check(l)
	if r.OK || !strings.Contains(problems(r), "Too much of S1 was rewritten") {
		t.Fatalf("a fresh summary was accepted: %s", problems(r))
	}
}

func TestResumeLineGrowthFails(t *testing.T) {
	l := full()
	l[5].Text += " This work also reduced costs, improved reliability for every downstream team, and set the standard for later platforms."
	if r := check(l); r.OK || !strings.Contains(problems(r), "words longer") {
		t.Fatalf("a bloated line was accepted: %s", problems(r))
	}
}

func TestResumeBulletUnderWrongHeadingFails(t *testing.T) {
	l := full()
	l[7], l[9] = l[9], l[7] // a Tradesman bullet under Steritech, a Steritech bullet under Tradesman
	r := check(l)
	if r.OK || !strings.Contains(problems(r), "belongs under the heading") {
		t.Fatalf("a misplaced bullet was accepted: %s", problems(r))
	}
	l = full()
	l[3], l[4] = l[4], l[3] // a bullet before any heading
	if r := check(l); r.OK {
		t.Fatal("a bullet with no heading above it was accepted")
	}
}

func TestResumeHeadingMustNameTheJob(t *testing.T) {
	l := full()
	l[3].Text = "Initech | Principal Engineer | 2019 – Present"
	r := check(l)
	if r.OK || !strings.Contains(problems(r), "must name") {
		t.Fatalf("a renamed employer was accepted: %s", problems(r))
	}
}

func TestResumeFactInWrongKindOfLineFails(t *testing.T) {
	l := full()
	l[3].Kind = "" // a role fact as a plain bullet
	if r := check(l); r.OK || !strings.Contains(problems(r), "belongs in a heading") {
		t.Fatalf("%s", problems(r))
	}
}

func TestCoverModeIsNotHeldToTheResumeRules(t *testing.T) {
	r := Check(master, Document{Lines: []Line{{Text: "At Acme I architected 21+ microservices.", Facts: []string{"A1"}}}}, Options{})
	if !r.OK {
		t.Fatal(problems(r))
	}
}

// An unconfirmed fact must not be silently left off the resume.
func TestResumeUnconfirmedFactBlocks(t *testing.T) {
	b := facts.Bank{Facts: append(append([]facts.Fact{}, master.Facts...),
		facts.Fact{ID: "S2", Type: "summary", Text: "A draft summary nobody confirmed."})}
	r := Check(b, Document{Lines: full()}, Options{Resume: true})
	if r.OK || !strings.Contains(problems(r), "S2 is not confirmed") {
		t.Fatalf("an unconfirmed fact was ignored: %s", problems(r))
	}
	b.Facts[len(b.Facts)-1].Optional = true // the user can mark it optional
	if r := Check(b, Document{Lines: full()}, Options{Resume: true}); !r.OK {
		t.Fatal(problems(r))
	}
}
