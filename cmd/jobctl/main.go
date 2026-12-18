// Command jobctl is SlopApply's Go helper. AI agents (Claude Code today,
// possibly another provider later) reach the system only through these
// commands, with plain YAML or JSON in and out. Nothing here names a model
// or provider; provider-specific prompts live in that provider's own folder
// (for Claude Code, .claude/).
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/justinclev/SlopApply/internal/boards"
	"github.com/justinclev/SlopApply/internal/claims"
	"github.com/justinclev/SlopApply/internal/contact"
	"github.com/justinclev/SlopApply/internal/draft"
	"github.com/justinclev/SlopApply/internal/facts"
	"github.com/justinclev/SlopApply/internal/fit"
	"github.com/justinclev/SlopApply/internal/jobs"
	"github.com/justinclev/SlopApply/internal/profile"
	"github.com/justinclev/SlopApply/internal/render"
	"github.com/justinclev/SlopApply/internal/resume"
	"gopkg.in/yaml.v3"
)

const usage = `usage:
  jobctl profile show   print the saved profile (or the defaults) and what is missing, as JSON
  jobctl profile save   read a profile as YAML on stdin, check it, and save it if it passes
  jobctl resume import <file>   save a .docx, .txt or .md file as the master resume
  jobctl resume show    say whether a resume is saved (file, size, sha256), as JSON
  jobctl resume text    print the saved resume as plain text
  jobctl facts show     print the fact bank and how many facts are confirmed, as JSON
  jobctl claims check [--mode resume|cover] [--max-words N]   read a tailored document as YAML on stdin and check every line against your confirmed facts, as JSON.
                        --mode resume also requires every confirmed fact to stay, light edits only, and bullets under their own job
  jobctl draft save <job> <resume|cover>   check the document on stdin against your facts, and save it as the approved draft for that job only if it passes
  jobctl contact show   print your saved name and contact line, as JSON
  jobctl contact save   read name, location, phone, email and links as YAML on stdin and save them
  jobctl board read --system greenhouse|ashby|lever|smartrecruiters --company <board name> [--match word,word] [--limit N] [--id <job id> | --full]
                        read the open jobs on one company's public board. --match keeps jobs whose title or location contains any of the whole words.
                        Without --full the job descriptions are left out; --id returns one job with its description
  jobctl board from-url <address>...   learn employer boards from Greenhouse, Lever or Ashby job addresses (for example from web search results) and remember them
  jobctl board find --company <name>   look for a company's board on the three systems by its likely names, and remember what exists
  jobctl board list   list the boards learned so far (there is no built-in list)
  jobctl search --match word,word [--in-text word,word] [--limit N]   read every remembered board, keep jobs whose title or location has any whole word, drop duplicates, newest first.
                        --in-text also requires the description to contain one of the words (for a tech stack: golang,kubernetes). Reports how many boards were read, how many failed and how many jobs were on them
  jobctl packet stage <run>   copy the approved resume and cover letter files (Word and PDF) into outbox/ in the project folder (or $SLOPAPPLY_OUTBOX),
                        because the browser can only attach files from a folder the session can reach. It refuses if that folder is not ignored by git
  jobctl packet unstage <run>   delete those copies once the application is sent
  jobctl form plan <run> [--page N]   read an application form as JSON on stdin ({"fields":[{id,label,type,required,options,accept}]}) and decide what goes in each field.
                        Fields are ready (from your contact details or approved files), yours (only you can answer), draft, unknown, library (your earlier answer, to confirm) or skip
  jobctl form answer <run> <field-id> <value>   record the user's answer for a field that needed one. Every answer is also saved for later forms
  jobctl form handoff <run> "<what the user must do>"   record a step only the user can do (login, account, CAPTCHA, emailed code, a first-step upload, the final Submit). The gate stays closed until it is cleared
  jobctl form handoff <run> --done   clear the waiting steps once the user says they did them; every page must then be checked again
  jobctl form remember <run>   save every answer the user gave on an earlier plan (for runs from before answers were saved automatically)
  jobctl form forget "<question>"   delete one saved answer (the question text, or its key from form library). Do this only when the user asks
  jobctl form library   how many answers are saved, and which questions (not the answers)
  jobctl form check <run> [--page N]   read what the page shows as JSON on stdin ({"fields":[{id,value}]}) and compare it with the plan; exits 1 on any difference
  jobctl form gate <run> --job <id>   yes only if the job is approved, no field is waiting for the user, and the page passed a check against the current plan. It never submits
  jobctl job check-url <address>   say whether the address may be fetched (https only; never LinkedIn, Glassdoor or Indeed; never a local or private address)
  jobctl job add --url <address> --found-via <where> [--title T --company C --location L]   record a job you found yourself; --found-via is linkedin, glassdoor, indeed, referral, "company site" or other
  jobctl job list [--status S]   list the jobs you have added, or those in one state
  jobctl job status <id> <state>   move a job to new, picked, prepared, approved, applied, skipped or rejected
  jobctl cover export <job>   same for the approved cover letter (one page)
  jobctl resume export <job> [--allow-long]   write the approved resume for a job as resume.docx and resume.pdf in its runs folder, after checking both say exactly what was approved
  jobctl cover preview [--markdown]   same for a cover letter, signed with the saved name
  jobctl resume preview [--markdown]   read a tailored resume as YAML on stdin and print it as the user will see it, with the saved name and contact line on top.
                        Refuses if no contact details are saved
  jobctl gaps   read YAML on stdin (posting: text, terms: [{term, aliases, required}], optional lines: the draft) and say which terms the posting uses that your
                        confirmed facts show (covered), only an unconfirmed fact shows, or nothing shows (gaps, to ask the user about, never to write in). A term that is not in the posting is ignored
  jobctl review score --mode resume|cover   read the reviewer's YAML (scores 0-2 per dimension, comments) on stdin; check it is complete and evidenced, and compute the total and ready from it
  jobctl review signals --mode resume|cover   read YAML on stdin (posting, lines) and measure what a reviewer would guess at: runs of words copied from the posting, what the first screen shows, length
  jobctl review eval-prompt <case>   print the prompt to send the reviewer for a seeded test case in evals/reviewer/
  jobctl review grade <case>   read the reviewer's answer on stdin and say whether it did what the case requires
  jobctl facts coach [--limit N] [--dismiss F012:no_number]   list facts a resume can do little with (no number, no starting point, weak opening, no tools named, duplicates), each as a question for the user.
                        --dismiss stops asking about one finding
  jobctl facts amend <id> [--allow-changes]   replace one fact's text with the new text on stdin. Changing a confirmed fact needs --allow-changes, only when the user approved the exact new wording
  jobctl facts add [--confirmed]   add one fact (YAML on stdin, no id). It is unconfirmed unless --confirmed, which is only for a fact the user just said is true
  jobctl facts save [--allow-changes]   read the fact bank as YAML on stdin, check it, and save it if it passes. A save that would remove a fact,
                        or change or unconfirm a confirmed one, is refused unless --allow-changes is given. Every save backs up the previous bank first
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 2 && args[0] == "profile" {
		switch args[1] {
		case "show":
			return profileShow(stdout, stderr)
		case "save":
			return profileSave(stdin, stdout, stderr)
		}
	}
	if len(args) == 2 && args[0] == "contact" {
		switch args[1] {
		case "show":
			return contactShow(stdout, stderr)
		case "save":
			return contactSave(stdin, stdout, stderr)
		}
	}
	if len(args) == 3 && args[0] == "resume" && args[1] == "export" {
		return resumeExport(args[2], "resume", false, stdout, stderr)
	}
	if len(args) == 4 && args[0] == "resume" && args[1] == "export" && args[3] == "--allow-long" {
		return resumeExport(args[2], "resume", true, stdout, stderr)
	}
	if len(args) >= 2 && args[0] == "board" && args[1] == "read" {
		return boardRead(args[2:], stdout, stderr)
	}
	if len(args) >= 2 && args[0] == "board" {
		return boardCmd(args[1:], stdout, stderr)
	}
	if len(args) == 1 && args[0] == "gaps" {
		return gapsCmd(stdin, stdout, stderr)
	}
	if len(args) >= 1 && args[0] == "review" {
		return reviewCmd(args[1:], stdin, stdout, stderr)
	}
	if len(args) >= 1 && args[0] == "packet" {
		return stageCmd(args[1:], stdout, stderr)
	}
	if len(args) >= 1 && args[0] == "form" {
		return formCmd(args[1:], stdin, stdout, stderr)
	}
	if len(args) >= 1 && args[0] == "search" {
		return searchCmd(args[1:], stdout, stderr)
	}
	if len(args) >= 2 && args[0] == "job" {
		return jobCmd(args[1:], stdout, stderr)
	}
	if len(args) == 3 && args[0] == "cover" && args[1] == "export" {
		return resumeExport(args[2], "cover", false, stdout, stderr)
	}
	if len(args) >= 2 && len(args) <= 3 && args[0] == "resume" && args[1] == "preview" {
		return resumePreview(args[2:], false, stdin, stdout, stderr)
	}
	if len(args) >= 2 && len(args) <= 3 && args[0] == "cover" && args[1] == "preview" {
		return resumePreview(args[2:], true, stdin, stdout, stderr)
	}
	if len(args) >= 1 && args[0] == "resume" {
		return resumeCmd(args[1:], stdout, stderr)
	}
	if len(args) == 3 && args[0] == "draft" && args[1] == "save" {
		fmt.Fprint(stderr, usage)
		return 2
	}
	if len(args) == 4 && args[0] == "draft" && args[1] == "save" {
		return draftSave(args[2], args[3], stdin, stdout, stderr)
	}
	if len(args) >= 2 && args[0] == "claims" && args[1] == "check" {
		return claimsCheck(args[2:], stdin, stdout, stderr)
	}
	if len(args) >= 2 && args[0] == "facts" {
		switch {
		case len(args) == 2 && args[1] == "show":
			return factsShow(stdout, stderr)
		case args[1] == "save" && len(args) == 2:
			return factsSave(false, stdin, stdout, stderr)
		case args[1] == "save" && len(args) == 3 && args[2] == "--allow-changes":
			return factsSave(true, stdin, stdout, stderr)
		case args[1] == "coach":
			return factsCoachCmd(args[2:], stdout, stderr)
		case args[1] == "amend" && (len(args) == 3 || (len(args) == 4 && args[3] == "--allow-changes")):
			return factsAmendCmd(args[2], len(args) == 4, stdin, stdout, stderr)
		case args[1] == "add" && (len(args) == 2 || (len(args) == 3 && args[2] == "--confirmed")):
			return factsAddCmd(len(args) == 3, stdin, stdout, stderr)
		}
	}
	fmt.Fprint(stderr, usage)
	return 2
}

func dataDir(stderr io.Writer) (string, bool) {
	dir, err := profile.DataDir()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return "", false
	}
	return dir, true
}

func resumeCmd(args []string, stdout, stderr io.Writer) int {
	dir, ok := dataDir(stderr)
	if !ok {
		return 1
	}
	switch {
	case len(args) == 2 && args[0] == "import":
		info, err := resume.Import(dir, args[1])
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return writeJSON(stdout, stderr, info)
	case len(args) == 1 && args[0] == "show":
		info, err := resume.Show(dir)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return writeJSON(stdout, stderr, info)
	case len(args) == 1 && args[0] == "text":
		s, err := resume.Text(dir)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintln(stdout, s)
		return 0
	}
	fmt.Fprint(stderr, usage)
	return 2
}

type factsShowResult struct {
	Saved     bool         `json:"saved"`
	Total     int          `json:"total"`
	Confirmed int          `json:"confirmed"`
	Problems  []string     `json:"problems"`
	Facts     []facts.Fact `json:"facts"`
}

func factsShow(stdout, stderr io.Writer) int {
	dir, ok := dataDir(stderr)
	if !ok {
		return 1
	}
	bank, saved, err := facts.Load(dir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	r := factsShowResult{Saved: saved, Total: len(bank.Facts), Problems: []string{}, Facts: bank.Facts}
	for _, f := range bank.Facts {
		if f.Confirmed {
			r.Confirmed++
		}
	}
	if saved {
		if p := bank.Validate(); p != nil {
			r.Problems = p
		}
	}
	return writeJSON(stdout, stderr, r)
}

func factsSave(allowChanges bool, stdin io.Reader, stdout, stderr io.Writer) int {
	b, err := io.ReadAll(stdin)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	var bank facts.Bank
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(&bank); err != nil && err != io.EOF {
		writeJSON(stdout, stderr, saveResult{Problems: []string{"Could not read the fact bank: " + err.Error()}})
		return 1
	}
	if probs := bank.Validate(); len(probs) > 0 {
		writeJSON(stdout, stderr, saveResult{Problems: probs})
		return 1
	}
	dir, ok := dataDir(stderr)
	if !ok {
		return 1
	}
	old, _, err := facts.Load(dir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if probs := facts.Guard(old, bank); len(probs) > 0 && !allowChanges {
		probs = append(probs, "Nothing was saved. Add facts without touching existing ones, or, only if the user asked for this exact change, save again with --allow-changes.")
		writeJSON(stdout, stderr, saveResult{Problems: probs})
		return 1
	}
	if _, err := facts.Backup(dir); err != nil { // every save keeps the previous bank
		fmt.Fprintln(stderr, err)
		return 1
	}
	if err := facts.Save(dir, bank); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return writeJSON(stdout, stderr, saveResult{Saved: true, Problems: []string{}})
}

// showResult is the contract an agent reads; keep it stable.
type showResult struct {
	Saved   bool            `json:"saved"`
	Missing []string        `json:"missing"`
	Profile profile.Profile `json:"profile"`
}

func profileShow(stdout, stderr io.Writer) int {
	dir, err := profile.DataDir()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	p, ok, err := profile.Load(dir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	missing := p.Validate()
	if missing == nil {
		missing = []string{}
	}
	return writeJSON(stdout, stderr, showResult{Saved: ok, Missing: missing, Profile: p})
}

type saveResult struct {
	Saved    bool     `json:"saved"`
	Problems []string `json:"problems"`
}

func profileSave(stdin io.Reader, stdout, stderr io.Writer) int {
	b, err := io.ReadAll(stdin)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	p := profile.Default()
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true) // a misspelled key is an error, not silently dropped
	if err := dec.Decode(&p); err != nil && err != io.EOF {
		writeJSON(stdout, stderr, saveResult{Problems: []string{"Could not read the profile: " + err.Error()}})
		return 1
	}
	if probs := p.Validate(); len(probs) > 0 {
		writeJSON(stdout, stderr, saveResult{Problems: probs})
		return 1
	}
	dir, err := profile.DataDir()
	if err == nil {
		err = profile.Save(dir, p)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return writeJSON(stdout, stderr, saveResult{Saved: true, Problems: []string{}})
}

func writeJSON(stdout, stderr io.Writer, v any) int {
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func claimsCheck(flags []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return claimsRun(flags, stdin, stdout, stderr, nil)
}

// claimsRun checks a document read from stdin. If keep is not nil, it gets
// the raw document bytes once they pass.
func claimsRun(flags []string, stdin io.Reader, stdout, stderr io.Writer, keep func([]byte) int) int {
	var opt claims.Options
	for len(flags) > 0 {
		if len(flags) < 2 {
			fmt.Fprint(stderr, usage)
			return 2
		}
		switch flags[0] {
		case "--max-words":
			n, err := strconv.Atoi(flags[1])
			if err != nil || n <= 0 {
				fmt.Fprintln(stderr, "--max-words needs a positive number")
				return 2
			}
			opt.MaxWords = n
		case "--mode":
			if flags[1] != "resume" && flags[1] != "cover" {
				fmt.Fprintln(stderr, "--mode must be resume or cover")
				return 2
			}
			opt.Resume = flags[1] == "resume"
		default:
			fmt.Fprint(stderr, usage)
			return 2
		}
		flags = flags[2:]
	}
	dir, ok := dataDir(stderr)
	if !ok {
		return 1
	}
	bank, saved, err := facts.Load(dir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if !saved {
		writeJSON(stdout, stderr, claims.Result{Problems: []claims.Problem{{Problem: "There is no fact bank yet."}}})
		return 1
	}
	b, err := io.ReadAll(stdin)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	var doc claims.Document
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(&doc); err != nil && err != io.EOF {
		writeJSON(stdout, stderr, claims.Result{Problems: []claims.Problem{{Problem: "Could not read the document: " + err.Error()}}})
		return 1
	}
	res := claims.Check(bank, doc, opt)
	if !res.OK || keep == nil {
		writeJSON(stdout, stderr, res)
	}
	if !res.OK {
		return 1
	}
	if keep != nil {
		return keep(b)
	}
	return 0
}

func draftSave(job, kind string, stdin io.Reader, stdout, stderr io.Writer) int {
	if kind == "resume" { // a resume is never saved without the user's name and contact line
		if _, ok := requireContact(stdout, stderr); !ok {
			return 1
		}
	}
	var flags []string
	if kind == "resume" {
		flags = []string{"--mode", "resume"} // a saved resume always meets the resume rules
	}
	return claimsRun(flags, stdin, stdout, stderr, func(doc []byte) int {
		dir, ok := dataDir(stderr)
		if !ok {
			return 1
		}
		s, err := draft.Save(dir, job, kind, doc)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return writeJSON(stdout, stderr, s)
	})
}

// requireContact loads the saved contact details, or says what is missing.
func requireContact(stdout, stderr io.Writer) (contact.Contact, bool) {
	dir, ok := dataDir(stderr)
	if !ok {
		return contact.Contact{}, false
	}
	c, saved, err := contact.Load(dir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return contact.Contact{}, false
	}
	if !saved || len(c.Validate()) > 0 {
		writeJSON(stdout, stderr, saveResult{Problems: []string{"Your name and contact details are not saved yet. Save them first with: jobctl contact save"}})
		return contact.Contact{}, false
	}
	return c, true
}

func contactShow(stdout, stderr io.Writer) int {
	dir, ok := dataDir(stderr)
	if !ok {
		return 1
	}
	c, saved, err := contact.Load(dir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	missing := c.Validate()
	if missing == nil {
		missing = []string{}
	}
	return writeJSON(stdout, stderr, struct {
		Saved   bool            `json:"saved"`
		Missing []string        `json:"missing"`
		Contact contact.Contact `json:"contact"`
	}{saved, missing, c})
}

func contactSave(stdin io.Reader, stdout, stderr io.Writer) int {
	b, err := io.ReadAll(stdin)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	var c contact.Contact
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(&c); err != nil && err != io.EOF {
		writeJSON(stdout, stderr, saveResult{Problems: []string{"Could not read the contact details: " + err.Error()}})
		return 1
	}
	if probs := c.Validate(); len(probs) > 0 {
		writeJSON(stdout, stderr, saveResult{Problems: probs})
		return 1
	}
	dir, ok := dataDir(stderr)
	if !ok {
		return 1
	}
	if err := contact.Save(dir, c); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return writeJSON(stdout, stderr, saveResult{Saved: true, Problems: []string{}})
}

func resumePreview(opts []string, letter bool, stdin io.Reader, stdout, stderr io.Writer) int {
	markdown := len(opts) == 1 && opts[0] == "--markdown"
	if len(opts) > 0 && !markdown {
		fmt.Fprintln(stderr, "Use: preview [--markdown]")
		return 1
	}
	c, ok := requireContact(stdout, stderr)
	if !ok {
		return 1
	}
	b, err := io.ReadAll(stdin)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	var doc claims.Document
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(&doc); err != nil && err != io.EOF {
		fmt.Fprintln(stderr, "Could not read the document:", err)
		return 1
	}
	var blocks []render.Block
	if letter {
		blocks = render.LetterLayout(c, doc)
	} else {
		blocks = render.Layout(c, doc, bankCategories(stderr))
	}
	if markdown {
		fmt.Fprint(stdout, render.Markdown(blocks))
	} else {
		fmt.Fprint(stdout, render.PlainText(blocks))
	}
	return 0
}

// bankCategories returns a lookup from a skill fact's ID to its category.
func bankCategories(stderr io.Writer) func(string) string {
	dir, ok := dataDir(stderr)
	if !ok {
		return nil
	}
	bank, _, err := facts.Load(dir)
	if err != nil {
		return nil
	}
	m := map[string]string{}
	for _, f := range bank.Facts {
		m[f.ID] = f.Category
	}
	return func(id string) string { return m[id] }
}

// resumeExport writes the approved resume for a job as Word and PDF files,
// then reads both back and refuses to keep them unless they say exactly what
// the approved text says.
func resumeExport(job, kind string, allowLong bool, stdout, stderr io.Writer) int {
	c, ok := requireContact(stdout, stderr)
	if !ok {
		return 1
	}
	dir, ok := dataDir(stderr)
	if !ok {
		return 1
	}
	b, err := os.ReadFile(filepath.Join(dir, "runs", job, kind+".yaml"))
	if err != nil {
		fmt.Fprintln(stderr, "No approved resume saved for that job. Approve and save it first.")
		return 1
	}
	var doc claims.Document
	if err := yaml.Unmarshal(b, &doc); err != nil {
		fmt.Fprintln(stderr, "Could not read the saved resume:", err)
		return 1
	}
	blocks := render.Layout(c, doc, bankCategories(stderr))
	if kind == "cover" {
		blocks = render.LetterLayout(c, doc)
	}
	docx, err := render.Docx(blocks)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	pdf, pages, err := render.Pdf(blocks)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	var problems []string
	got, err := render.DocxLines(docx)
	want := render.Lines(blocks)
	if err != nil || strings.Join(got, "\n") != strings.Join(want, "\n") {
		problems = append(problems, "The Word file does not match the approved text.")
	}
	if render.PdfText(pdf) != render.PdfExpect(blocks) {
		problems = append(problems, "The PDF does not match the approved text.")
	}
	if limit := map[string]int{"resume": 2, "cover": 1}[kind]; pages > limit && !allowLong {
		problems = append(problems, fmt.Sprintf("The %s runs to %d pages; the limit is %d.", kind, pages, limit))
	}
	if len(problems) > 0 {
		writeJSON(stdout, stderr, saveResult{Problems: problems})
		return 1
	}
	out := filepath.Join(dir, "runs", job)
	if err := os.WriteFile(filepath.Join(out, kind+".docx"), docx, 0o600); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if err := os.WriteFile(filepath.Join(out, kind+".pdf"), pdf, 0o600); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return writeJSON(stdout, stderr, struct {
		Docx  string `json:"docx"`
		Pdf   string `json:"pdf"`
		Pages int    `json:"pages"`
	}{filepath.Join(out, kind+".docx"), filepath.Join(out, kind+".pdf"), pages})
}

func jobCmd(args []string, stdout, stderr io.Writer) int {
	dir, ok := dataDir(stderr)
	if !ok {
		return 1
	}
	refuse := func(msg string) int {
		writeJSON(stdout, stderr, saveResult{Problems: []string{msg}})
		return 1
	}
	switch args[0] {
	case "status":
		if len(args) != 3 {
			return refuse("Use: job status <id> <state>")
		}
		j, err := jobs.SetStatus(dir, args[1], args[2])
		if err != nil {
			return refuse(err.Error())
		}
		return writeJSON(stdout, stderr, struct {
			Job jobs.Job `json:"job"`
		}{j})
	case "list":
		all, err := jobs.Load(dir)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if len(args) == 3 && args[1] == "--status" {
			var keep []jobs.Job
			for _, j := range all {
				if j.Status == args[2] {
					keep = append(keep, j)
				}
			}
			all = keep
		}
		if all == nil {
			all = []jobs.Job{}
		}
		return writeJSON(stdout, stderr, struct {
			Jobs []jobs.Job `json:"jobs"`
		}{all})
	case "check-url":
		if len(args) != 2 {
			return refuse("Give one address.")
		}
		clean, err := jobs.CheckURL(args[1], jobs.SystemResolver)
		if err != nil {
			return refuse(err.Error())
		}
		return writeJSON(stdout, stderr, struct {
			OK  bool   `json:"ok"`
			URL string `json:"url"`
		}{true, clean})
	case "add":
		var j jobs.Job
		raw := ""
		rest := args[1:]
		for i := 0; i+1 < len(rest); i += 2 {
			switch rest[i] {
			case "--url":
				raw = rest[i+1]
			case "--found-via":
				j.FoundVia = rest[i+1]
			case "--title":
				j.Title = rest[i+1]
			case "--company":
				j.Company = rest[i+1]
			case "--location":
				j.Location = rest[i+1]
			default:
				return refuse("Unknown option " + rest[i])
			}
		}
		if len(rest)%2 != 0 {
			return refuse("Every option needs a value.")
		}
		if raw != "" {
			clean, err := jobs.CheckURL(raw, jobs.SystemResolver)
			if err != nil {
				return refuse(err.Error())
			}
			j.URL = clean
		}
		saved, dup, err := jobs.Add(dir, j)
		if err != nil {
			return refuse(err.Error())
		}
		return writeJSON(stdout, stderr, struct {
			Job       jobs.Job `json:"job"`
			Duplicate bool     `json:"already_added"`
		}{saved, dup})
	}
	return refuse("Unknown job command.")
}

func boardRead(args []string, stdout, stderr io.Writer) int {
	refuse := func(msg string) int {
		writeJSON(stdout, stderr, saveResult{Problems: []string{msg}})
		return 1
	}
	var system, company, id string
	var match []string
	limit, full := 50, false
	for i := 0; i < len(args); i++ {
		if args[i] == "--full" {
			full = true
			continue
		}
		if i+1 >= len(args) {
			return refuse("Every option needs a value.")
		}
		v := args[i+1]
		switch args[i] {
		case "--system":
			system = v
		case "--company":
			company = v
		case "--id":
			id = v
		case "--limit":
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 {
				return refuse("--limit needs a positive number.")
			}
			limit = n
		case "--match":
			for _, w := range strings.Split(v, ",") {
				if w = strings.ToLower(strings.TrimSpace(w)); w != "" {
					match = append(match, w)
				}
			}
		default:
			return refuse("Unknown option " + args[i])
		}
		i++
	}
	if system == "" || company == "" {
		return refuse("Give --system and --company.")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	all, err := boards.New().Read(ctx, system, company)
	if err != nil {
		return refuse(err.Error())
	}
	if system == "smartrecruiters" && id != "" { // the list has no description; fetch this one posting's
		if d, err := boards.New().SmartDetail(ctx, company, id); err == nil {
			for i := range all {
				if all[i].ID == id {
					all[i] = d
				}
			}
		}
	}
	var keep []boards.Posting
	for _, p := range all {
		if id != "" && p.ID != id {
			continue
		}
		if len(match) > 0 {
			hay := strings.ToLower(p.Title + " " + p.Location)
			hit := false
			for _, w := range match { // whole words, so "go" does not match "Chicago"
				re := regexp.MustCompile(`(^|[^a-z0-9])` + regexp.QuoteMeta(w) + `($|[^a-z0-9])`)
				hit = hit || re.MatchString(hay)
			}
			if !hit {
				continue
			}
		}
		keep = append(keep, p)
	}
	total := len(keep)
	if len(keep) > limit {
		keep = keep[:limit]
	}
	for i := range keep {
		if !full && id == "" {
			keep[i].Description = ""
		}
	}
	if keep == nil {
		keep = []boards.Posting{}
	}
	return writeJSON(stdout, stderr, struct {
		OnBoard int              `json:"on_board"`
		Matched int              `json:"matched"`
		Shown   int              `json:"shown"`
		Jobs    []boards.Posting `json:"jobs"`
	}{len(all), total, len(keep), keep})
}

func boardCmd(args []string, stdout, stderr io.Writer) int {
	refuse := func(msg string) int {
		writeJSON(stdout, stderr, saveResult{Problems: []string{msg}})
		return 1
	}
	dir, ok := dataDir(stderr)
	if !ok {
		return 1
	}
	switch args[0] {
	case "list":
		bs, err := boards.LoadRegistry(dir)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if bs == nil {
			bs = []boards.Board{}
		}
		return writeJSON(stdout, stderr, struct {
			Boards []boards.Board `json:"boards"`
		}{bs})
	case "from-url":
		var add []boards.Board
		var skipped []string
		for _, a := range args[1:] {
			if sys, name, _, ok := boards.ParseURL(a); ok {
				add = append(add, boards.Board{System: sys, Name: name, Source: "job address"})
			} else {
				skipped = append(skipped, a)
			}
		}
		n, err := boards.Remember(dir, add)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if add == nil {
			add = []boards.Board{}
		}
		if skipped == nil {
			skipped = []string{}
		}
		return writeJSON(stdout, stderr, struct {
			Recognised []boards.Board `json:"recognised"`
			NewlyAdded int            `json:"newly_added"`
			NotBoards  []string       `json:"not_a_board_address"`
		}{add, n, skipped})
	case "find":
		if len(args) != 3 || args[1] != "--company" {
			return refuse("Use: board find --company <name>")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		found := boards.New().Find(ctx, args[2])
		n, err := boards.Remember(dir, found)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if found == nil {
			found = []boards.Board{}
		}
		return writeJSON(stdout, stderr, struct {
			Found      []boards.Board `json:"found"`
			NewlyAdded int            `json:"newly_added"`
			Note       string         `json:"note"`
		}{found, n, "Matches are by name only. Check each one is the right company before using it."})
	}
	return refuse("Unknown board command.")
}

func searchCmd(args []string, stdout, stderr io.Writer) int {
	var words, inText []string
	limit := 100
	for i := 0; i+1 < len(args); i += 2 {
		switch args[i] {
		case "--match":
			for _, w := range strings.Split(args[i+1], ",") {
				if w = strings.ToLower(strings.TrimSpace(w)); w != "" {
					words = append(words, w)
				}
			}
		case "--in-text":
			for _, w := range strings.Split(args[i+1], ",") {
				if w = strings.ToLower(strings.TrimSpace(w)); w != "" {
					inText = append(inText, w)
				}
			}
		case "--limit":
			n, err := strconv.Atoi(args[i+1])
			if err != nil || n < 1 {
				writeJSON(stdout, stderr, saveResult{Problems: []string{"--limit needs a positive number."}})
				return 1
			}
			limit = n
		default:
			writeJSON(stdout, stderr, saveResult{Problems: []string{"Unknown option " + args[i]}})
			return 1
		}
	}
	dir, ok := dataDir(stderr)
	if !ok {
		return 1
	}
	bs, err := boards.LoadRegistry(dir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if len(bs) == 0 {
		writeJSON(stdout, stderr, saveResult{Problems: []string{"No boards are known yet. Find some first: web-search the job sites' own addresses and pass the results to board from-url, or use board find --company."}})
		return 1
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	res := boards.New().Search(ctx, bs, words, inText)
	total := len(res.Jobs)
	if total > limit {
		res.Jobs = res.Jobs[:limit]
	}
	rows := fit.Assess(dir, res.Jobs)
	for i := range rows { // descriptions stay out of this list; board read --id returns one
		rows[i].Description = ""
	}
	return writeJSON(stdout, stderr, struct {
		BoardsRead   int       `json:"boards_read"`
		BoardsFailed []string  `json:"boards_failed"`
		OnBoards     int       `json:"on_boards"`
		Matched      int       `json:"matched"`
		Shown        int       `json:"shown"`
		Jobs         []fit.Row `json:"jobs"`
	}{res.BoardsRead, res.BoardsFailed, res.OnBoards, res.Matched, len(rows), rows})
}
