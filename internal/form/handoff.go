package form

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// Handoff is a step only the user can do: a login, an account, a CAPTCHA, an
// emailed code, a first-step upload they want to make themselves, the final
// Submit. While one is pending, nothing is sent and the gate stays closed.
type Handoff struct {
	What string `json:"what"` // what the user must do, and where
	At   string `json:"at"`
}

const handoffFile = "handoffs.json"

func LoadHandoffs(dir, run string) []Handoff {
	var h []Handoff
	if b, err := os.ReadFile(filepath.Join(dir, "runs", run, handoffFile)); err == nil {
		json.Unmarshal(b, &h)
	}
	return h
}

func saveHandoffs(dir, run string, h []Handoff) error {
	b, _ := json.Marshal(h)
	return os.WriteFile(filepath.Join(dir, "runs", run, handoffFile), b, 0o600)
}

// AddHandoff records that the user is needed.
func AddHandoff(dir, run, what string) error {
	return saveHandoffs(dir, run, append(LoadHandoffs(dir, run), Handoff{what, time.Now().UTC().Format(time.RFC3339)}))
}

// ClearHandoffs records that the user said they did what was asked.
func ClearHandoffs(dir, run string) error { return saveHandoffs(dir, run, nil) }
