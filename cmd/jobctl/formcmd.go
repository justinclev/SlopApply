package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"

	"github.com/justinclev/SlopApply/internal/contact"
	"github.com/justinclev/SlopApply/internal/form"
	"github.com/justinclev/SlopApply/internal/jobs"
)

func runPath(dir, run, f string) string { return filepath.Join(dir, "runs", run, f) }

func loadPlan(dir, run string) (form.Plan, error) {
	var p form.Plan
	b, err := os.ReadFile(runPath(dir, run, "form-plan.json"))
	if err != nil {
		return p, fmt.Errorf("No form plan for %q yet. Run: jobctl form plan %s", run, run)
	}
	return p, json.Unmarshal(b, &p)
}

func savePlan(dir, run string, p form.Plan) error {
	b, _ := json.MarshalIndent(p, "", "  ")
	return os.WriteFile(runPath(dir, run, "form-plan.json"), b, 0o600)
}

// takePage removes "--page N" from args and returns N (1 if absent).
func takePage(args []string) ([]string, int, bool) {
	n := 1
	var out []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--page" {
			if i+1 >= len(args) {
				return nil, 0, false
			}
			v, err := strconv.Atoi(args[i+1])
			if err != nil || v < 1 {
				return nil, 0, false
			}
			n = v
			i++
			continue
		}
		out = append(out, args[i])
	}
	return out, n, true
}

func formCmd(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	refuse := func(msg string) int {
		writeJSON(stdout, stderr, saveResult{Problems: []string{msg}})
		return 1
	}
	args, page, pageOK := takePage(args)
	if !pageOK {
		return refuse("--page needs a number, 1 or higher.")
	}
	if len(args) == 2 && args[0] == "forget" { // form forget "<question>": delete one saved answer
		dir, ok := dataDir(stderr)
		if !ok {
			return 1
		}
		gone, err := form.Forget(dir, args[1])
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if !gone {
			return refuse("No saved answer matches that question. Run: jobctl form library")
		}
		return writeJSON(stdout, stderr, saveResult{Saved: true, Problems: []string{}})
	}
	if len(args) == 1 && args[0] == "library" { // form library: how many answers are saved, and their questions
		dir, ok := dataDir(stderr)
		if !ok {
			return 1
		}
		lib := form.LoadLibrary(dir)
		qs := []string{}
		for k := range lib {
			qs = append(qs, k)
		}
		sort.Strings(qs)
		return writeJSON(stdout, stderr, struct {
			Count     int      `json:"count"`
			Questions []string `json:"questions"`
		}{len(lib), qs})
	}
	if len(args) < 2 {
		return refuse("Use: form plan|answer|handoff|remember|check|gate <run> ...")
	}
	dir, ok := dataDir(stderr)
	if !ok {
		return 1
	}
	sub, run := args[0], args[1]
	if _, err := os.Stat(filepath.Join(dir, "runs", run)); err != nil {
		return refuse("No saved documents for " + run + ".")
	}
	switch sub {
	case "plan":
		c, saved, err := contact.Load(dir)
		if err != nil || !saved {
			return refuse("Your name and contact details are not saved.")
		}
		var in struct {
			Fields []form.Field `json:"fields"`
		}
		if err := json.NewDecoder(stdin).Decode(&in); err != nil || len(in.Fields) == 0 {
			return refuse(`Send the form as JSON on stdin: {"fields":[{"id","label","type","required","options","accept"}]}`)
		}
		abs := func(f string) string { // the staged copy is the one the browser can attach
			if s := filepath.Join(outboxDir(), run, f); fileExists(s) {
				return s
			}
			if fileExists(runPath(dir, run, f)) {
				return runPath(dir, run, f)
			}
			return ""
		}
		p := form.Build(in.Fields, form.Inputs{Contact: c, Answers: form.LoadLibrary(dir)},
			form.Docs{ResumeDocx: abs("resume.docx"), ResumePDF: abs("resume.pdf"), CoverDocx: abs("cover.docx"), CoverPDF: abs("cover.pdf")})
		if old, err := loadPlan(dir, run); err == nil {
			p = old.WithPage(page, p) // keep the other pages of a multi-page form
		} else {
			p = form.Plan{}.WithPage(page, p)
		}
		if err := savePlan(dir, run, p); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		os.Remove(runPath(dir, run, "form-check.json")) // a changed plan has not been checked
		open := p.Open()
		if open == nil {
			open = []form.Entry{}
		}
		return writeJSON(stdout, stderr, struct {
			Plan form.Plan    `json:"plan"`
			Open []form.Entry `json:"needs_you"`
		}{p, open})
	case "answer":
		// form answer <run> <field-id> <value> [--remember]
		if len(args) < 4 {
			return refuse("Use: form answer <run> <field-id> <value> [--remember]")
		}
		p, err := loadPlan(dir, run)
		if err != nil {
			return refuse(err.Error())
		}
		label := ""
		for _, e := range p.Entries {
			if e.Field.ID == args[2] {
				label = e.Field.Label
			}
		}
		if !p.Resolve(args[2], args[3]) {
			return refuse("That field is not waiting for an answer.")
		}
		// every answer the user gives is kept for later forms (--remember is accepted and ignored)
		if label != "" {
			if err := form.Remember(dir, label, args[3]); err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
		}
		savePlan(dir, run, p)
		os.Remove(runPath(dir, run, "form-check.json"))
		return writeJSON(stdout, stderr, struct {
			StillOpen int `json:"still_open"`
		}{len(p.Open())})
	case "handoff":
		// form handoff <run> "<what the user must do>"   or   form handoff <run> --done
		if len(args) == 3 && args[2] == "--done" {
			if err := form.ClearHandoffs(dir, run); err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
			os.Remove(runPath(dir, run, "form-check.json")) // the page changed while the user worked: check again
			return writeJSON(stdout, stderr, saveResult{Saved: true, Problems: []string{}})
		}
		if len(args) != 3 || args[2] == "" {
			return refuse(`Use: form handoff <run> "<what the user must do>" or form handoff <run> --done`)
		}
		if err := form.AddHandoff(dir, run, args[2]); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return writeJSON(stdout, stderr, struct {
			Waiting []form.Handoff `json:"waiting_on_user"`
		}{form.LoadHandoffs(dir, run)})
	case "remember":
		// form remember <run>: keep every answer the user gave on this run's plan
		p, err := loadPlan(dir, run)
		if err != nil {
			return refuse(err.Error())
		}
		n := 0
		for _, e := range p.Entries {
			if e.Source == "your answer for this job" && e.Value != "" && e.Field.Label != "" {
				if err := form.Remember(dir, e.Field.Label, e.Value); err != nil {
					fmt.Fprintln(stderr, err)
					return 1
				}
				n++
			}
		}
		return writeJSON(stdout, stderr, struct {
			Saved int `json:"answers_saved"`
		}{n})
	case "check":
		p, err := loadPlan(dir, run)
		if err != nil {
			return refuse(err.Error())
		}
		var in struct {
			Fields []form.Observed `json:"fields"`
		}
		if err := json.NewDecoder(stdin).Decode(&in); err != nil {
			return refuse(`Send what the page shows as JSON on stdin: {"fields":[{"id","value"}]}`)
		}
		pp := p.OnPage(page)
		if len(pp.Entries) == 0 {
			return refuse(fmt.Sprintf("The plan has no fields on page %d.", page))
		}
		probs := form.Check(pp, in.Fields)
		if probs == nil {
			probs = []form.Problem{}
		}
		res := struct {
			OK       bool           `json:"ok"`
			Page     int            `json:"page"`
			PlanHash string         `json:"plan_hash"`
			Problems []form.Problem `json:"problems"`
		}{len(probs) == 0, page, pp.Hash(), probs}
		// one record per page, so a check of page 2 cannot clear page 1
		pages := map[string]pageCheck{}
		if b, err := os.ReadFile(runPath(dir, run, "form-check.json")); err == nil {
			json.Unmarshal(b, &pages)
		}
		pages[strconv.Itoa(page)] = pageCheck{res.OK, res.PlanHash}
		b, _ := json.Marshal(pages)
		os.WriteFile(runPath(dir, run, "form-check.json"), b, 0o600)
		code := writeJSON(stdout, stderr, res)
		if !res.OK {
			return 1
		}
		return code
	case "gate":
		// form gate <run> --job <id>: may the send go ahead?
		if len(args) != 4 || args[2] != "--job" {
			return refuse("Use: form gate <run> --job <job id>")
		}
		var why []string
		p, err := loadPlan(dir, run)
		if err != nil {
			return refuse(err.Error())
		}
		if j, ok := findJob(dir, args[3]); !ok || j.Status != "approved" {
			why = append(why, "The user has not approved this job's documents (its state must be approved).")
		}
		if n := len(p.Open()); n > 0 {
			why = append(why, fmt.Sprintf("%d field(s) still need the user's answer.", n))
		}
		pages := map[string]pageCheck{}
		if b, err := os.ReadFile(runPath(dir, run, "form-check.json")); err == nil {
			json.Unmarshal(b, &pages)
		}
		for _, h := range form.LoadHandoffs(dir, run) {
			why = append(why, "Waiting on the user: "+h.What)
		}
		for _, n := range p.Pages() {
			if c, ok := pages[strconv.Itoa(n)]; !ok || !c.OK || c.PlanHash != p.OnPage(n).Hash() {
				why = append(why, fmt.Sprintf("Page %d has not passed a read-back check against the current plan.", n))
			}
		}
		if why == nil {
			why = []string{}
		}
		writeJSON(stdout, stderr, struct {
			Go      bool     `json:"go"`
			Reasons []string `json:"reasons"`
			Note    string   `json:"note"`
		}{len(why) == 0, why, "A yes here means only that the checks pass. The tool never presses Submit: the user does."})
		if len(why) > 0 {
			return 1
		}
		return 0
	}
	return refuse("Unknown form command.")
}

func findJob(dir, id string) (jobs.Job, bool) {
	all, _ := jobs.Load(dir)
	for _, j := range all {
		if j.ID == id {
			return j, true
		}
	}
	return jobs.Job{}, false
}

type pageCheck struct {
	OK       bool   `json:"ok"`
	PlanHash string `json:"plan_hash"`
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }
