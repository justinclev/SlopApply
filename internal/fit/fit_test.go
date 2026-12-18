package fit

import (
	"testing"

	"github.com/justinclev/SlopApply/internal/boards"
)

func TestWarningsAndMatch(t *testing.T) {
	rows := Assess(t.TempDir(), []boards.Posting{
		{Title: "Go Engineer", Company: "Jobgether", Posted: "2020-01-01"},
		{Title: "Dev", Company: "Acme", Pay: "$100K", Posted: "2999-01-01"},
	})
	if len(rows) != 2 {
		t.Fatal(rows)
	}
	var w string
	for _, r := range rows {
		if r.Company == "Jobgether" {
			for _, x := range r.Warnings {
				w += x + ";"
			}
		} else if len(r.Warnings) != 0 {
			t.Fatalf("clean job warned: %v", r.Warnings)
		}
	}
	for _, want := range []string{"pay unknown", "over 60 days", "intermediary"} {
		if !contains(w, want) {
			t.Errorf("missing warning %q in %q", want, w)
		}
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
