// Package draft stores approved tailored documents for one job under the
// private data folder, with a content hash so later steps can tell whether a
// file changed after the user approved it.
package draft

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"regexp"
)

var slug = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

// Kinds are the document types a job packet holds.
var Kinds = []string{"resume", "cover"}

type Saved struct {
	Job    string `json:"job"`
	Kind   string `json:"kind"`
	File   string `json:"file"`
	SHA256 string `json:"sha256"`
}

// Save writes data as runs/<job>/<kind>.yaml in dir. It never overwrites with
// a different job's path: the job slug is restricted to lowercase letters,
// digits and hyphens, so it cannot climb out of the runs folder.
func Save(dir, job, kind string, data []byte) (Saved, error) {
	if !slug.MatchString(job) {
		return Saved{}, errors.New("the job name must be lowercase letters, digits and hyphens, such as acme-senior-go-engineer")
	}
	known := false
	for _, k := range Kinds {
		known = known || k == kind
	}
	if !known {
		return Saved{}, errors.New("the kind must be resume or cover")
	}
	d := filepath.Join(dir, "runs", job)
	if err := os.MkdirAll(d, 0o700); err != nil {
		return Saved{}, err
	}
	dst := filepath.Join(d, kind+".yaml")
	tmp, err := os.CreateTemp(d, kind+".*.tmp")
	if err != nil {
		return Saved{}, err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return Saved{}, err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return Saved{}, err
	}
	if err := tmp.Close(); err != nil {
		return Saved{}, err
	}
	if err := os.Rename(tmp.Name(), dst); err != nil {
		return Saved{}, err
	}
	h := sha256.Sum256(data)
	return Saved{Job: job, Kind: kind, File: dst, SHA256: hex.EncodeToString(h[:])}, nil
}
