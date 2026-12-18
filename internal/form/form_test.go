package form

import (
	"strings"
	"testing"

	"github.com/justinclev/SlopApply/internal/contact"
)

var me = contact.Contact{Name: "Justin Q Example", Location: "Monroe, NC", Phone: "(803) 555-0100", Email: "j@example.com",
	Links: []string{"github.com/jex", "linkedin.com/in/jex"}}

func build(t *testing.T, fs ...Field) map[string]Entry {
	p := Build(fs, Inputs{Contact: me, Answers: map[string]string{"do you require visa sponsorship": "No"}},
		Docs{ResumeDocx: "/r/resume.docx", ResumePDF: "/r/resume.pdf", CoverPDF: "/r/cover.pdf"})
	m := map[string]Entry{}
	for _, e := range p.Entries {
		m[e.Field.ID] = e
	}
	return m
}

func TestPlanFillsOnlyWhatItMay(t *testing.T) {
	m := build(t,
		Field{ID: "a", Label: "First Name*", Type: "text", Required: true},
		Field{ID: "b", Label: "Last Name", Type: "text", Required: true},
		Field{ID: "c", Label: "Email *", Type: "email", Required: true},
		Field{ID: "d", Label: "Phone", Type: "tel"},
		Field{ID: "e", Label: "LinkedIn Profile", Type: "url"},
		Field{ID: "f", Label: "Resume/CV", Type: "file", Accept: ".pdf,.doc,.docx", Required: true},
		Field{ID: "g", Label: "Do you require visa sponsorship?", Type: "radio", Required: true},
		Field{ID: "h", Label: "Are you authorized to work in the US?", Type: "radio", Required: true},
		Field{ID: "i", Label: "Why Anthropic?", Type: "textarea", Required: true},
		Field{ID: "j", Label: "Additional Information", Type: "textarea"},
		Field{ID: "k", Label: "Favorite color", Type: "text", Required: true},
		Field{ID: "l", Label: "What is your required salary?", Type: "text", Required: true},
		Field{ID: "m", Label: "I agree", Type: "checkbox", Required: true},
		Field{ID: "n", Label: "Cover letter", Type: "file", Accept: ".pdf"},
	)
	want := map[string][2]string{
		"a": {Ready, "Justin"}, "b": {Ready, "Q Example"}, "c": {Ready, "j@example.com"}, "d": {Ready, "(803) 555-0100"},
		"e": {Ready, "https://linkedin.com/in/jex"}, "f": {Ready, "/r/resume.docx"},
		"g": {Library, "No"}, "h": {Yours, ""}, "i": {Draft, ""}, "j": {Skip, ""}, "k": {Unknown, ""},
		"l": {Yours, ""}, "m": {Yours, ""}, "n": {Ready, "/r/cover.pdf"},
	}
	for id, w := range want {
		if m[id].Status != w[0] || m[id].Value != w[1] {
			t.Errorf("%s (%s): got %s %q, want %s %q", id, m[id].Field.Label, m[id].Status, m[id].Value, w[0], w[1])
		}
	}
}

// A user's own statements are never filled by tool, even when another rule matches.
func TestYoursBeatsEveryOtherRule(t *testing.T) {
	m := build(t, Field{ID: "x", Label: "Please confirm your email and certify this is true", Type: "email", Required: true},
		Field{ID: "y", Label: "Phone number for background check", Type: "tel", Required: true})
	for _, id := range []string{"x", "y"} {
		if m[id].Status != Yours || m[id].Value != "" {
			t.Errorf("%s was %s %q", id, m[id].Status, m[id].Value)
		}
	}
}

func TestOpenAndResolve(t *testing.T) {
	p := Build([]Field{{ID: "h", Label: "Authorized to work?", Type: "radio", Required: true}, {ID: "a", Label: "First name", Type: "text"}},
		Inputs{Contact: me}, Docs{})
	if len(p.Open()) != 1 {
		t.Fatal(p.Open())
	}
	if p.Resolve("a", "x") {
		t.Fatal("a ready field was overwritten")
	}
	if !p.Resolve("h", "Yes") || len(p.Open()) != 0 {
		t.Fatal("resolving did not close the field")
	}
}

func TestCheckCatchesWhatTheSiteDid(t *testing.T) {
	p := Build([]Field{
		{ID: "a", Label: "First name", Type: "text", Required: true},
		{ID: "d", Label: "Phone", Type: "tel"},
		{ID: "f", Label: "Resume", Type: "file", Accept: ".pdf", Required: true},
		{ID: "j", Label: "Additional info", Type: "textarea"},
	}, Inputs{Contact: me}, Docs{ResumePDF: "/r/resume.pdf"})
	good := []Observed{{"a", " justin "}, {"d", "+1 803-555-0100"}, {"f", "resume.pdf"}, {"j", ""}}
	if ps := Check(p, good); len(ps) != 0 {
		t.Fatalf("good page flagged: %v", ps)
	}
	bad := []Observed{{"a", "Justine"}, {"d", "803-555-9999"}, {"f", "old-resume.pdf"}, {"j", "filled by site"}}
	ps := Check(p, bad)
	var all string
	for _, x := range ps {
		all += x.ID + ":" + x.Problem + ";"
	}
	for _, w := range []string{"a:the page shows a different value", "d:the page shows a different phone", "f:the attached file", "j:the field was left blank on purpose"} {
		if !strings.Contains(all, w) {
			t.Errorf("missing %q in %s", w, all)
		}
	}
	if ps := Check(p, nil); len(ps) == 0 {
		t.Fatal("a page that was not read back passed")
	}
}
