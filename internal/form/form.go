// Package form decides what goes in each field of an application form and
// checks, after filling, that the page says what was planned. It never touches
// a browser: the browser agent reads the form into a Schema, asks for a Plan,
// types what the plan says, then reads the page back for Check.
package form

import (
	"regexp"
	"sort"
	"strings"

	"github.com/justinclev/SlopApply/internal/contact"
)

// Field is one input as the browser agent read it from the page.
type Field struct {
	ID       string   `json:"id"`    // any stable handle the agent chooses
	Label    string   `json:"label"` // the question text the person sees
	Type     string   `json:"type"`  // text, email, tel, url, textarea, radio, checkbox, select, file
	Required bool     `json:"required"`
	Options  []string `json:"options,omitempty"`
	Accept   string   `json:"accept,omitempty"` // for file inputs
}

// Statuses of a planned field.
const (
	Ready   = "ready"   // filled from saved contact details or the approved documents
	Yours   = "yours"   // a statement only the user can make: needs their answer now
	Draft   = "draft"   // a written answer that does not exist yet
	Unknown = "unknown" // required, and nothing the tool can fill it from
	Skip    = "skip"    // optional and nothing to put: left blank
	Library = "library" // the user gave this answer before; they confirm it for this form
)

type Entry struct {
	Field  Field  `json:"field"`
	Status string `json:"status"`
	Value  string `json:"value,omitempty"` // text to type, option to pick, or file to attach
	Source string `json:"source,omitempty"`
	Why    string `json:"why,omitempty"`
	Page   int    `json:"page,omitempty"` // which page of a multi-page form (0 means 1)
}

func (e Entry) PageNo() int {
	if e.Page < 1 {
		return 1
	}
	return e.Page
}

type Plan struct {
	Entries []Entry `json:"entries"`
}

// Inputs are what a plan may be built from.
type Inputs struct {
	Contact contact.Contact
	Answers map[string]string // the user's earlier answers, keyed by Key(label)
}

var (
	yoursRe = regexp.MustCompile(`(?i)sponsor|visa|authori[sz]|eligible to work|right to work|legally|gender|\brace\b|ethnic|hispanic|latino|veteran|disabilit|sexual orientation|pronoun|certify|acknowledg|\bagree\b|consent|attest|i confirm|background check|criminal|convict|felony|signature|\bsign\b|captcha|salary|compensation|pay expect|notice period|relocat|clearance|date of birth|\bage\b|citizen|identity verification|ai policy`)
	essayRe = regexp.MustCompile(`(?i)why |tell us|describe|explain|what makes|motivat|cover letter|additional information|anything else`)
)

// Key normalises a question to a stable key for the answer library.
func Key(label string) string {
	s := strings.ToLower(label)
	s = regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

// Docs names the files the packet attached for this job.
type Docs struct {
	ResumeDocx, ResumePDF, CoverDocx, CoverPDF string
}

func pickFile(accept, docx, pdf string) (string, bool) {
	a := strings.ToLower(accept)
	switch {
	case docx != "" && (strings.Contains(a, "docx") || strings.Contains(a, "wordprocessingml")):
		return docx, true
	case pdf != "" && (a == "" || strings.Contains(a, "pdf")):
		return pdf, true
	}
	return "", false
}

// Build maps every field to a status and, where the tool may, a value.
func Build(fields []Field, in Inputs, docs Docs) Plan {
	var p Plan
	for _, f := range fields {
		p.Entries = append(p.Entries, plan(f, in, docs))
	}
	return p
}

func plan(f Field, in Inputs, docs Docs) Entry {
	e := Entry{Field: f}
	l := strings.ToLower(f.Label)
	c := in.Contact
	skipOrUnknown := func(why string) Entry {
		if f.Required {
			e.Status, e.Why = Unknown, why
		} else {
			e.Status = Skip
		}
		return e
	}
	// the user's own statements come first, so no pattern below can fill one
	if yoursRe.MatchString(l) {
		if v, ok := in.Answers[Key(f.Label)]; ok {
			e.Status, e.Value, e.Source = Library, v, "your earlier answer"
			e.Why = "confirm this answer for this job"
			return e
		}
		e.Status, e.Why = Yours, "only you can answer this"
		return e
	}
	if f.Type == "file" {
		switch {
		case strings.Contains(l, "cover"):
			if v, ok := pickFile(f.Accept, docs.CoverDocx, docs.CoverPDF); ok {
				e.Status, e.Value, e.Source = Ready, v, "approved cover letter"
				return e
			}
		case strings.Contains(l, "resume") || strings.Contains(l, "cv") || l == "":
			if v, ok := pickFile(f.Accept, docs.ResumeDocx, docs.ResumePDF); ok {
				e.Status, e.Value, e.Source = Ready, v, "approved resume"
				return e
			}
		}
		return skipOrUnknown("no approved file fits this upload")
	}
	first, last := splitName(c.Name)
	set := func(v, src string) Entry {
		if strings.TrimSpace(v) == "" {
			return skipOrUnknown("not in your saved contact details")
		}
		e.Status, e.Value, e.Source = Ready, v, src
		return e
	}
	switch {
	case has(l, "first name", "given name"):
		return set(first, "contact details")
	case has(l, "last name", "family name", "surname"):
		return set(last, "contact details")
	case has(l, "full name") || l == "name" || strings.HasPrefix(l, "name ") && !strings.Contains(l, "company") && !strings.Contains(l, "employee"):
		return set(c.Name, "contact details")
	case f.Type == "email" || has(l, "email", "e-mail"):
		return set(c.Email, "contact details")
	case f.Type == "tel" || has(l, "phone", "mobile"):
		return set(c.Phone, "contact details")
	case has(l, "linkedin"):
		return set(link(c, "linkedin.com"), "contact details")
	case has(l, "github"):
		return set(link(c, "github.com"), "contact details")
	case has(l, "website", "portfolio"):
		return set(otherLink(c), "contact details")
	case has(l, "current location", "location", "city"):
		return set(c.Location, "contact details")
	}
	if v, ok := in.Answers[Key(f.Label)]; ok {
		e.Status, e.Value, e.Source = Library, v, "your earlier answer"
		e.Why = "confirm this answer for this job"
		return e
	}
	if f.Type == "textarea" || essayRe.MatchString(l) {
		if !f.Required {
			e.Status = Skip
			return e
		}
		e.Status, e.Why = Draft, "needs a written answer you approve"
		return e
	}
	return skipOrUnknown("nothing saved to answer this")
}

func has(l string, subs ...string) bool {
	for _, s := range subs {
		if strings.Contains(l, s) {
			return true
		}
	}
	return false
}

func splitName(n string) (string, string) {
	f := strings.Fields(n)
	switch len(f) {
	case 0:
		return "", ""
	case 1:
		return f[0], ""
	}
	return f[0], strings.Join(f[1:], " ")
}

func link(c contact.Contact, host string) string {
	for _, l := range c.Links {
		if strings.Contains(strings.ToLower(l), host) {
			if !strings.HasPrefix(l, "http") {
				return "https://" + l
			}
			return l
		}
	}
	return ""
}

func otherLink(c contact.Contact) string {
	for _, l := range c.Links {
		ll := strings.ToLower(l)
		if !strings.Contains(ll, "linkedin.com") && !strings.Contains(ll, "github.com") {
			return l
		}
	}
	return ""
}

// Resolve records the user's answer for a field that needed one, or their
// confirmation of a library answer. Ready and skipped fields are not changed.
func (p *Plan) Resolve(id, value string) bool {
	for i := range p.Entries {
		e := &p.Entries[i]
		if e.Field.ID != id {
			continue
		}
		switch e.Status {
		case Yours, Unknown, Draft, Library:
			e.Status, e.Value, e.Source, e.Why = Ready, value, "your answer for this job", ""
			return true
		}
	}
	return false
}

// OnPage returns the plan for one page of the form.
func (p Plan) OnPage(n int) Plan {
	var out Plan
	for _, e := range p.Entries {
		if e.PageNo() == n {
			out.Entries = append(out.Entries, e)
		}
	}
	return out
}

// Pages lists the page numbers the plan covers, lowest first.
func (p Plan) Pages() []int {
	seen := map[int]bool{}
	var out []int
	for _, e := range p.Entries {
		if n := e.PageNo(); !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	sort.Ints(out)
	return out
}

// WithPage replaces one page of the plan with new entries, keeping the others.
func (p Plan) WithPage(n int, add Plan) Plan {
	var out Plan
	for _, e := range p.Entries {
		if e.PageNo() != n {
			out.Entries = append(out.Entries, e)
		}
	}
	for _, e := range add.Entries {
		e.Page = n
		out.Entries = append(out.Entries, e)
	}
	return out
}

// Open lists the fields that still need the user before anything can be sent.
func (p Plan) Open() []Entry {
	var out []Entry
	for _, e := range p.Entries {
		switch e.Status {
		case Yours, Unknown, Draft, Library:
			out = append(out, e)
		}
	}
	return out
}

// Observed is one field as the browser agent read it back from the page.
type Observed struct {
	ID    string `json:"id"`
	Value string `json:"value"` // the visible chosen value, file name, or text
}

type Problem struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	Problem string `json:"problem"`
}

func norm(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }
func digits(s string) string {
	return regexp.MustCompile(`\D`).ReplaceAllString(s, "")
}

// Check compares the page with the plan. Any problem means stop.
func Check(p Plan, seen []Observed) []Problem {
	by := map[string]string{}
	got := map[string]bool{}
	for _, o := range seen {
		by[o.ID], got[o.ID] = o.Value, true
	}
	var out []Problem
	add := func(e Entry, s string) { out = append(out, Problem{e.Field.ID, e.Field.Label, s}) }
	for _, e := range p.Entries {
		v := by[e.Field.ID]
		switch e.Status {
		case Ready:
			switch {
			case !got[e.Field.ID]:
				add(e, "the field was not read back")
			case e.Field.Type == "tel" && digits(v) != digits(e.Value) && !strings.HasSuffix(digits(v), digits(e.Value)):
				add(e, "the page shows a different phone number")
			case e.Field.Type == "file" && !hasToken(v, baseName(e.Value)):
				add(e, "the attached file is not the approved one")
			case e.Field.Type != "tel" && e.Field.Type != "file" && norm(v) != norm(e.Value):
				add(e, "the page shows a different value than planned")
			}
		case Skip:
			if strings.TrimSpace(v) != "" && e.Field.Type != "radio" && e.Field.Type != "checkbox" {
				add(e, "the field was left blank on purpose but has a value (the site may have filled it in)")
			}
		default:
			add(e, "this field was never resolved ("+e.Status+")")
		}
		if e.Field.Required && (e.Status == Ready) && strings.TrimSpace(v) == "" {
			add(e, "a required field is empty")
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func baseName(p string) string {
	if i := strings.LastIndexAny(p, `/\`); i >= 0 {
		return p[i+1:]
	}
	return p
}

// hasToken is true if the page text has the file name as a whole word, so
// "old-resume.pdf" does not pass for "resume.pdf" but "resume.pdf 45 KB" does.
func hasToken(page, name string) bool {
	for _, tok := range strings.Fields(norm(page)) {
		if tok == norm(name) {
			return true
		}
	}
	return false
}
