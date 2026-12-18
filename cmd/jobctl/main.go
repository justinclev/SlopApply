// Command jobctl is SlopApply's Go helper. AI agents (Claude Code today,
// possibly another provider later) reach the system only through these
// commands, with plain YAML or JSON in and out. Nothing here names a model
// or provider; provider-specific prompts live in that provider's own folder
// (for Claude Code, .claude/).
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/justinclev/SlopApply/internal/claims"
	"github.com/justinclev/SlopApply/internal/contact"
	"github.com/justinclev/SlopApply/internal/draft"
	"github.com/justinclev/SlopApply/internal/facts"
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
  jobctl resume preview   read a tailored resume as YAML on stdin and print it as the user will see it, with the saved name and contact line on top.
                        Refuses if no contact details are saved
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
	if len(args) == 2 && args[0] == "resume" && args[1] == "preview" {
		return resumePreview(stdin, stdout, stderr)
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

func resumePreview(stdin io.Reader, stdout, stderr io.Writer) int {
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
	fmt.Fprint(stdout, render.ResumeText(c, doc))
	return 0
}
