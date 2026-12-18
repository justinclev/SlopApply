package jobs

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// FoundVia is where the user found the job. It is kept apart from the
// employer's posting and is never used to pick a misleading form answer.
var FoundVia = []string{"linkedin", "glassdoor", "indeed", "referral", "company site", "board search", "other"}

// States a job moves through. The user applies; the tool never does.
var States = []string{"new", "picked", "prepared", "approved", "applied", "skipped", "rejected"}

type Job struct {
	ID       string `yaml:"id" json:"id"`
	URL      string `yaml:"url,omitempty" json:"url,omitempty"`
	Title    string `yaml:"title,omitempty" json:"title,omitempty"`
	Company  string `yaml:"company,omitempty" json:"company,omitempty"`
	Location string `yaml:"location,omitempty" json:"location,omitempty"`
	FoundVia string `yaml:"found_via" json:"found_via"`
	Status   string `yaml:"status" json:"status"`
	Added    string `yaml:"added" json:"added"`
}

type store struct {
	Jobs []Job `yaml:"jobs"`
}

const FileName = "jobs.yaml"

func Load(dir string) ([]Job, error) {
	b, err := os.ReadFile(filepath.Join(dir, FileName))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var s store
	if err := yaml.Unmarshal(b, &s); err != nil {
		return nil, fmt.Errorf("reading %s: %w", FileName, err)
	}
	return s.Jobs, nil
}

// Add records a job. A job needs an employer address, or a title and company
// to look for one. The same address added twice returns the existing job.
func Add(dir string, j Job) (Job, bool, error) {
	j.FoundVia = strings.ToLower(strings.TrimSpace(j.FoundVia))
	ok := false
	for _, v := range FoundVia {
		ok = ok || v == j.FoundVia
	}
	if !ok {
		return Job{}, false, fmt.Errorf("Say where you found the job: %s.", strings.Join(FoundVia, ", "))
	}
	if j.URL == "" && (strings.TrimSpace(j.Title) == "" || strings.TrimSpace(j.Company) == "") {
		return Job{}, false, errors.New("Give an employer address, or both a title and a company.")
	}
	all, err := Load(dir)
	if err != nil {
		return Job{}, false, err
	}
	key := j.URL
	if key == "" {
		key = strings.ToLower(j.Company + "|" + j.Title + "|" + j.Location)
	}
	sum := sha256.Sum256([]byte(key))
	j.ID = "job-" + hex.EncodeToString(sum[:])[:8]
	for _, e := range all {
		if e.ID == j.ID {
			return e, true, nil
		}
	}
	j.Status = "new"
	j.Added = time.Now().UTC().Format("2006-01-02")
	all = append(all, j)
	return j, false, save(dir, all)
}

// SetStatus moves a job to a new state.
func SetStatus(dir, id, status string) (Job, error) {
	ok := false
	for _, s := range States {
		ok = ok || s == status
	}
	if !ok {
		return Job{}, fmt.Errorf("Unknown state %q. Use one of: %s.", status, strings.Join(States, ", "))
	}
	all, err := Load(dir)
	if err != nil {
		return Job{}, err
	}
	for i := range all {
		if all[i].ID == id {
			all[i].Status = status
			return all[i], save(dir, all)
		}
	}
	return Job{}, fmt.Errorf("No job with id %q.", id)
}

// Known returns the saved job for an address, if there is one.
func Known(dir, url string) (Job, bool) {
	all, _ := Load(dir)
	for _, j := range all {
		if j.URL == url && url != "" {
			return j, true
		}
	}
	return Job{}, false
}

func save(dir string, all []Job) error {
	b, err := yaml.Marshal(store{all})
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
	tmp.Chmod(0o600)
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, FileName))
}
