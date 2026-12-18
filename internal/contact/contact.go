// Package contact holds the user's name and contact line. It is not part of
// the fact bank because it makes no claims, and it is never written by a
// model: code puts it at the top of every resume, exactly as saved.
package contact

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// FileName holds the contact details under a "contact" key. Other answers
// the forms need (design doc: answers.yaml) share the file and are kept.
const FileName = "answers.yaml"

type Contact struct {
	Name     string   `yaml:"name" json:"name"`
	Location string   `yaml:"location,omitempty" json:"location,omitempty"`
	Phone    string   `yaml:"phone,omitempty" json:"phone,omitempty"`
	Email    string   `yaml:"email" json:"email"`
	Links    []string `yaml:"links,omitempty" json:"links,omitempty"`
}

func (c Contact) Validate() []string {
	var ps []string
	if strings.TrimSpace(c.Name) == "" {
		ps = append(ps, "Add your name.")
	}
	if e := strings.TrimSpace(c.Email); e == "" || !strings.Contains(e, "@") || strings.ContainsAny(e, " \t\n") {
		ps = append(ps, "Add a valid email address.")
	}
	return ps
}

// Load returns the saved contact details. ok is false if none are saved.
func Load(dir string) (c Contact, ok bool, err error) {
	m, err := readAll(dir)
	if err != nil {
		return Contact{}, false, err
	}
	raw, has := m["contact"]
	if !has {
		return Contact{}, false, nil
	}
	b, err := yaml.Marshal(raw)
	if err != nil {
		return Contact{}, false, err
	}
	if err := yaml.Unmarshal(b, &c); err != nil {
		return Contact{}, false, fmt.Errorf("reading contact in %s: %w", FileName, err)
	}
	return c, true, nil
}

// Save writes the contact details, keeping any other answers in the file.
func Save(dir string, c Contact) error {
	m, err := readAll(dir)
	if err != nil {
		return err
	}
	m["contact"] = c
	b, err := yaml.Marshal(m)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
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

func readAll(dir string) (map[string]any, error) {
	b, err := os.ReadFile(filepath.Join(dir, FileName))
	if errors.Is(err, os.ErrNotExist) {
		return map[string]any{}, nil
	}
	if err != nil {
		return nil, err
	}
	m := map[string]any{}
	if err := yaml.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("reading %s: %w", FileName, err)
	}
	if m == nil {
		m = map[string]any{}
	}
	return m, nil
}
