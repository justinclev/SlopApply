package quality

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/justinclev/SlopApply/internal/claims"
	"github.com/justinclev/SlopApply/internal/facts"
	"gopkg.in/yaml.v3"
)

// Case is one seeded draft with what a good reviewer must say about it. Cases
// use made-up people, never real data. They are how a change to the reviewer's
// prompt is tested before anyone trusts it.
type Case struct {
	Name    string        `yaml:"name"`
	Mode    string        `yaml:"mode"`
	Posting string        `yaml:"posting"`
	Facts   []facts.Fact  `yaml:"facts"`
	Lines   []claims.Line `yaml:"lines"`
	Terms   []Term        `yaml:"terms"`
	Expect  Expect        `yaml:"expect"`
}

type Expect struct {
	Ready       *bool  `yaml:"ready"`        // the computed verdict
	Flag        []Flag `yaml:"flag"`         // the reviewer must comment on this line
	NotBlocking []int  `yaml:"not_blocking"` // the reviewer must not block these lines
}

type Flag struct {
	Line     int   `yaml:"line"`
	Blocking *bool `yaml:"blocking,omitempty"` // if set, the comment must (or must not) block
}

func LoadCase(path string) (Case, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Case{}, err
	}
	var c Case
	dec := yaml.NewDecoder(strings.NewReader(string(b)))
	dec.KnownFields(true)
	if err := dec.Decode(&c); err != nil {
		return Case{}, fmt.Errorf("%s: %w", path, err)
	}
	if c.Mode != "resume" && c.Mode != "cover" {
		return Case{}, fmt.Errorf("%s: mode must be resume or cover", path)
	}
	return c, nil
}

func (c Case) Bank() facts.Bank { return facts.Bank{Facts: c.Facts} }

// Prompt is exactly what the reviewer agent should be sent for this case.
func (c Case) Prompt() string {
	f, _ := yaml.Marshal(facts.Bank{Facts: c.Facts})
	d, _ := yaml.Marshal(claims.Document{Lines: c.Lines})
	sig, _ := json.MarshalIndent(ComputeSignals(c.Mode, c.Bank(), SignalsInput{Posting: c.Posting, Lines: c.Lines}), "", "  ")
	kw := "(not used for a cover letter)"
	if c.Mode == "resume" {
		b, _ := json.MarshalIndent(Gaps(c.Bank(), GapInput{Posting: c.Posting, Terms: c.Terms, Lines: c.Lines}), "", "  ")
		kw = string(b)
	}
	return fmt.Sprintf("Mode: %s\n\nJob posting:\n%s\n\nConfirmed facts:\n%s\nDraft:\n%s\nCode signals:\n%s\n\nKeyword report:\n%s\n", c.Mode, c.Posting, f, d, sig, kw)
}

// Grade compares a reviewer's answer with what the case expects. It returns
// the reasons it fell short; none means the reviewer did its job.
func Grade(c Case, r Review) (Verdict, []string) {
	v := Score(c.Mode, r)
	if !v.Valid {
		return v, append([]string{"The answer is not a valid review."}, v.Problems...)
	}
	var fails []string
	if c.Expect.Ready != nil && v.Ready != *c.Expect.Ready {
		fails = append(fails, fmt.Sprintf("Expected ready=%v but the scores give ready=%v.", *c.Expect.Ready, v.Ready))
	}
	for _, f := range c.Expect.Flag {
		hit, blocked := false, false
		for _, cm := range r.Comments {
			if cm.Line == f.Line {
				hit, blocked = true, blocked || cm.Blocking
			}
		}
		switch {
		case !hit:
			fails = append(fails, fmt.Sprintf("Line %d should have been flagged and was not.", f.Line))
		case f.Blocking != nil && blocked != *f.Blocking:
			fails = append(fails, fmt.Sprintf("Line %d should have blocking=%v.", f.Line, *f.Blocking))
		}
	}
	for _, n := range c.Expect.NotBlocking {
		for _, cm := range r.Comments {
			if cm.Line == n && cm.Blocking {
				fails = append(fails, fmt.Sprintf("Line %d is fine and was blocked: %s", n, cm.Issue))
			}
		}
	}
	return v, fails
}
