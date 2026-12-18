package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/justinclev/SlopApply/internal/facts"
	"github.com/justinclev/SlopApply/internal/quality"
	"gopkg.in/yaml.v3"
)

func decodeYAML(stdin io.Reader, into any, strict bool) error {
	b, err := io.ReadAll(stdin)
	if err != nil {
		return err
	}
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(strict)
	if err := dec.Decode(into); err != nil && err != io.EOF {
		return err
	}
	return nil
}

func loadBank(stdout, stderr io.Writer) (facts.Bank, string, bool) {
	dir, ok := dataDir(stderr)
	if !ok {
		return facts.Bank{}, "", false
	}
	bank, saved, err := facts.Load(dir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return facts.Bank{}, "", false
	}
	if !saved {
		writeJSON(stdout, stderr, saveResult{Problems: []string{"There is no fact bank yet."}})
		return facts.Bank{}, "", false
	}
	return bank, dir, true
}

// gapsCmd: the posting terms the facts do and do not show.
func gapsCmd(stdin io.Reader, stdout, stderr io.Writer) int {
	var in quality.GapInput
	if err := decodeYAML(stdin, &in, true); err != nil || strings.TrimSpace(in.Posting) == "" || len(in.Terms) == 0 {
		writeJSON(stdout, stderr, saveResult{Problems: []string{"Send YAML on stdin: posting: |...  terms: [{term, aliases, required}]  and optionally lines: (the draft)."}})
		return 1
	}
	bank, _, ok := loadBank(stdout, stderr)
	if !ok {
		return 1
	}
	return writeJSON(stdout, stderr, quality.Gaps(bank, in))
}

func reviewCmd(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	refuse := func(msg string) int {
		writeJSON(stdout, stderr, saveResult{Problems: []string{msg}})
		return 1
	}
	if len(args) == 0 {
		return refuse("Use: review score|signals --mode resume|cover, review eval-prompt <case>, review grade <case>")
	}
	mode := ""
	if len(args) == 3 && args[1] == "--mode" && (args[2] == "resume" || args[2] == "cover") {
		mode = args[2]
	}
	switch {
	case args[0] == "score" && mode != "":
		var r quality.Review
		if err := decodeYAML(stdin, &r, false); err != nil {
			return refuse("Could not read the review: " + err.Error())
		}
		v := quality.Score(mode, r)
		code := writeJSON(stdout, stderr, v)
		if !v.Valid {
			return 1
		}
		return code
	case args[0] == "signals" && mode != "":
		var in quality.SignalsInput
		if err := decodeYAML(stdin, &in, true); err != nil {
			return refuse("Send YAML on stdin: posting: |...  lines: (the draft). " + err.Error())
		}
		bank, _, ok := loadBank(stdout, stderr)
		if !ok {
			return 1
		}
		return writeJSON(stdout, stderr, quality.ComputeSignals(mode, bank, in))
	case args[0] == "eval-prompt" && len(args) == 2:
		c, err := quality.LoadCase(args[1])
		if err != nil {
			return refuse(err.Error())
		}
		fmt.Fprint(stdout, c.Prompt())
		return 0
	case args[0] == "grade" && len(args) == 2:
		c, err := quality.LoadCase(args[1])
		if err != nil {
			return refuse(err.Error())
		}
		var r quality.Review
		if err := decodeYAML(stdin, &r, false); err != nil {
			return refuse("Could not read the review: " + err.Error())
		}
		v, fails := quality.Grade(c, r)
		if fails == nil {
			fails = []string{}
		}
		code := writeJSON(stdout, stderr, struct {
			Case     string   `json:"case"`
			Passed   bool     `json:"passed"`
			Failures []string `json:"failures"`
			Total    int      `json:"total"`
			Max      int      `json:"max"`
		}{c.Name, len(fails) == 0, fails, v.Total, v.Max})
		if len(fails) > 0 {
			return 1
		}
		return code
	}
	return refuse("Use: review score|signals --mode resume|cover, review eval-prompt <case>, review grade <case>")
}

const dismissedFile = "coach-dismissed.yaml"

func loadDismissed(dir string) map[string]bool {
	m := map[string]bool{}
	var l []string
	if b, err := os.ReadFile(filepath.Join(dir, dismissedFile)); err == nil {
		yaml.Unmarshal(b, &l)
	}
	for _, k := range l {
		m[k] = true
	}
	return m
}

func saveDismissed(dir string, m map[string]bool) error {
	var l []string
	for k := range m {
		l = append(l, k)
	}
	slices.Sort(l)
	b, _ := yaml.Marshal(l)
	return os.WriteFile(filepath.Join(dir, dismissedFile), b, 0o600)
}

var idRe = regexp.MustCompile(`^F(\d+)$`)

func nextFactID(b facts.Bank) string {
	max := 0
	for _, f := range b.Facts {
		if m := idRe.FindStringSubmatch(f.ID); m != nil {
			if n, _ := strconv.Atoi(m[1]); n > max {
				max = n
			}
		}
	}
	return fmt.Sprintf("F%03d", max+1)
}

// factsCoachCmd lists the facts a resume can do little with, as questions.
func factsCoachCmd(args []string, stdout, stderr io.Writer) int {
	limit := 8
	dismiss := ""
	for i := 0; i < len(args); i += 2 {
		if i+1 >= len(args) {
			writeJSON(stdout, stderr, saveResult{Problems: []string{"Use: facts coach [--limit N] [--dismiss F012:no_number]"}})
			return 1
		}
		switch args[i] {
		case "--limit":
			n, err := strconv.Atoi(args[i+1])
			if err != nil || n < 1 {
				writeJSON(stdout, stderr, saveResult{Problems: []string{"--limit needs a number, 1 or higher."}})
				return 1
			}
			limit = n
		case "--dismiss":
			dismiss = args[i+1]
		default:
			writeJSON(stdout, stderr, saveResult{Problems: []string{"Use: facts coach [--limit N] [--dismiss F012:no_number]"}})
			return 1
		}
	}
	bank, dir, ok := loadBank(stdout, stderr)
	if !ok {
		return 1
	}
	d := loadDismissed(dir)
	if dismiss != "" {
		d[dismiss] = true
		if err := saveDismissed(dir, d); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	}
	all := quality.Coach(bank, d)
	shown := all
	if len(shown) > limit {
		shown = shown[:limit]
	}
	if shown == nil {
		shown = []quality.Finding{}
	}
	return writeJSON(stdout, stderr, struct {
		Total    int               `json:"findings_total"`
		Shown    int               `json:"shown"`
		Findings []quality.Finding `json:"findings"`
	}{len(all), len(shown), shown})
}

// factsAmendCmd replaces one fact's text with the user's new wording.
func factsAmendCmd(id string, allow bool, stdin io.Reader, stdout, stderr io.Writer) int {
	refuse := func(msg string) int {
		writeJSON(stdout, stderr, saveResult{Problems: []string{msg}})
		return 1
	}
	b, _ := io.ReadAll(stdin)
	text := strings.TrimSpace(string(b))
	if text == "" {
		return refuse("Send the fact's new text on stdin.")
	}
	bank, dir, ok := loadBank(stdout, stderr)
	if !ok {
		return 1
	}
	next := facts.Bank{Facts: slices.Clone(bank.Facts)}
	var before string
	found := false
	for i := range next.Facts {
		if next.Facts[i].ID == id {
			before, next.Facts[i].Text, found = next.Facts[i].Text, text, true
		}
	}
	if !found {
		return refuse("There is no fact " + id + ".")
	}
	if probs := next.Validate(); len(probs) > 0 {
		return refuse(strings.Join(probs, " "))
	}
	if probs := facts.Guard(bank, next); len(probs) > 0 && !allow {
		return refuse(strings.Join(probs, " ") + " Nothing was saved. Only if the user approved this exact new wording, run it again with --allow-changes.")
	}
	if _, err := facts.Backup(dir); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if err := facts.Save(dir, next); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return writeJSON(stdout, stderr, struct {
		Saved  bool   `json:"saved"`
		ID     string `json:"id"`
		Before string `json:"before"`
		After  string `json:"after"`
	}{true, id, before, text})
}

// factsAddCmd adds one new fact. It is unconfirmed unless the user has just
// said, in chat, that it is true.
func factsAddCmd(confirmed bool, stdin io.Reader, stdout, stderr io.Writer) int {
	refuse := func(msg string) int {
		writeJSON(stdout, stderr, saveResult{Problems: []string{msg}})
		return 1
	}
	var f facts.Fact
	if err := decodeYAML(stdin, &f, true); err != nil || f.ID != "" {
		return refuse("Send one fact as YAML on stdin, without an id (one is assigned): type, text, and employer/title/start for a role or achievement.")
	}
	bank, dir, ok := loadBank(stdout, stderr)
	if !ok {
		return 1
	}
	f.ID, f.Confirmed = nextFactID(bank), confirmed
	next := facts.Bank{Facts: append(slices.Clone(bank.Facts), f)}
	if probs := next.Validate(); len(probs) > 0 {
		return refuse(strings.Join(probs, " "))
	}
	if _, err := facts.Backup(dir); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if err := facts.Save(dir, next); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return writeJSON(stdout, stderr, struct {
		Saved     bool   `json:"saved"`
		ID        string `json:"id"`
		Confirmed bool   `json:"confirmed"`
	}{true, f.ID, f.Confirmed})
}
