package form

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const answersFile = "answers.yaml"

// LoadLibrary returns the user's saved answers to repeated questions.
func LoadLibrary(dir string) map[string]string {
	b, err := os.ReadFile(filepath.Join(dir, answersFile))
	out := map[string]string{}
	if err != nil {
		return out
	}
	var m struct {
		Library map[string]string `yaml:"library"`
	}
	yaml.Unmarshal(b, &m)
	for k, v := range m.Library {
		out[k] = v
	}
	return out
}

// Remember saves an answer the user gave, keeping the rest of answers.yaml.
func Remember(dir, label, value string) error {
	all := map[string]any{}
	if b, err := os.ReadFile(filepath.Join(dir, answersFile)); err == nil {
		yaml.Unmarshal(b, &all)
	}
	lib, _ := all["library"].(map[string]any)
	if lib == nil {
		lib = map[string]any{}
	}
	lib[Key(label)] = value
	all["library"] = lib
	b, err := yaml.Marshal(all)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, answersFile+".*.tmp")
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
	return os.Rename(tmp.Name(), filepath.Join(dir, answersFile))
}

// Forget removes one saved answer, found by its question text or its key.
// It reports whether anything was removed.
func Forget(dir, question string) (bool, error) {
	all := map[string]any{}
	b, err := os.ReadFile(filepath.Join(dir, answersFile))
	if err != nil {
		return false, nil
	}
	yaml.Unmarshal(b, &all)
	lib, _ := all["library"].(map[string]any)
	k := Key(question)
	if _, ok := lib[k]; !ok {
		return false, nil
	}
	delete(lib, k)
	all["library"] = lib
	out, err := yaml.Marshal(all)
	if err != nil {
		return false, err
	}
	tmp, err := os.CreateTemp(dir, answersFile+".*.tmp")
	if err != nil {
		return false, err
	}
	defer os.Remove(tmp.Name())
	tmp.Chmod(0o600)
	if _, err := tmp.Write(out); err != nil {
		tmp.Close()
		return false, err
	}
	if err := tmp.Close(); err != nil {
		return false, err
	}
	return true, os.Rename(tmp.Name(), filepath.Join(dir, answersFile))
}

// Hash identifies a plan, so a check made on one plan cannot clear another.
func (p Plan) Hash() string {
	b, _ := json.Marshal(p)
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}
