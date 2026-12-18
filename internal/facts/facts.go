// Package facts holds the fact bank (facts.yaml): every true statement about
// the user's work, each with an ID. Tailoring may only choose, order and
// reword facts from this bank. The user confirms each fact before it is used.
package facts

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

const FileName = "facts.yaml"

// PersonalProject is the employer the bank gives to personal projects. They
// carry no dates, because a resume does not show any for them.
const PersonalProject = "Personal Project"

var Types = []string{"role", "achievement", "skill", "education", "certification", "summary", "other"}

// Fact is one true statement. Outcome, Metric and Evidence are optional so
// the first pass can be filled in one sitting.
type Fact struct {
	ID        string `yaml:"id" json:"id"`
	Type      string `yaml:"type" json:"type"`
	Employer  string `yaml:"employer,omitempty" json:"employer,omitempty"`
	Title     string `yaml:"title,omitempty" json:"title,omitempty"`
	Start     string `yaml:"start,omitempty" json:"start,omitempty"` // as written, e.g. 2021-03 or 2021
	End       string `yaml:"end,omitempty" json:"end,omitempty"`     // empty, or "present"
	Text      string `yaml:"text" json:"text"`
	Outcome   string `yaml:"outcome,omitempty" json:"outcome,omitempty"`
	Metric    string `yaml:"metric,omitempty" json:"metric,omitempty"`
	Evidence  string `yaml:"evidence,omitempty" json:"evidence,omitempty"`
	Source    string `yaml:"source,omitempty" json:"source,omitempty"` // where it came from, e.g. resume
	Confirmed bool   `yaml:"confirmed" json:"confirmed"`               // the user checked it is true
	// Optional marks a fact the tailor may leave off a resume. Every other
	// confirmed fact must stay on it.
	Optional bool `yaml:"optional,omitempty" json:"optional,omitempty"`
	// Category groups a skill on the resume (Languages, Databases, ...). It is
	// layout only: it says nothing about the user.
	Category string `yaml:"category,omitempty" json:"category,omitempty"`
}

type Bank struct {
	Facts []Fact `yaml:"facts" json:"facts"`
}

func Load(dir string) (Bank, bool, error) {
	b, err := os.ReadFile(filepath.Join(dir, FileName))
	if errors.Is(err, os.ErrNotExist) {
		return Bank{Facts: []Fact{}}, false, nil
	}
	if err != nil {
		return Bank{}, false, err
	}
	var bank Bank
	if err := yaml.Unmarshal(b, &bank); err != nil {
		return Bank{}, false, fmt.Errorf("reading %s: %w", FileName, err)
	}
	return bank, true, nil
}

func Save(dir string, bank Bank) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	b, err := yaml.Marshal(bank)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, FileName+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, FileName))
}

// Validate checks structure only. It does not judge whether a fact is true:
// that is the user's confirmation, and later the claim check.
func (b Bank) Validate() []string {
	var errs []string
	if len(b.Facts) == 0 {
		return []string{"The fact bank is empty."}
	}
	seen := map[string]bool{}
	for i, f := range b.Facts {
		who := fmt.Sprintf("Fact %d", i+1)
		if f.ID != "" {
			who = "Fact " + f.ID
		}
		switch {
		case strings.TrimSpace(f.ID) == "":
			errs = append(errs, who+": needs an id.")
		case seen[f.ID]:
			errs = append(errs, who+": the id is used twice.")
		}
		seen[f.ID] = true
		if !slices.Contains(Types, f.Type) {
			errs = append(errs, who+": type must be one of "+strings.Join(Types, ", ")+".")
		}
		if strings.TrimSpace(f.Text) == "" {
			errs = append(errs, who+": needs text.")
		}
		// An achievement or role with no employer, title and date could be
		// attached to the wrong job, which is how a false claim gets in.
		if f.Type == "achievement" || f.Type == "role" {
			project := strings.EqualFold(f.Employer, PersonalProject)
			if f.Employer == "" || f.Title == "" || (f.Start == "" && !project) {
				if project {
					errs = append(errs, who+": a "+f.Type+" needs employer and title.")
				} else {
					errs = append(errs, who+": a "+f.Type+" needs employer, title and start date.")
				}
			}
		}
	}
	return errs
}
