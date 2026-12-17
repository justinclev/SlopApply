package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const good = `search:
  titles: [Senior Go Engineer]
  pay: { salary_min: 130000 }
  employment: [full_time, contract]
  workplace: [remote, hybrid]
  locations: [Charlotte, NC within 30 miles]
`

func call(t *testing.T, stdin string, args ...string) (int, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(args, strings.NewReader(stdin), &out, &errb)
	return code, out.String() + errb.String()
}

func TestShowBeforeSaveListsMissing(t *testing.T) {
	t.Setenv("SLOPAPPLY_DATA", t.TempDir())
	code, out := call(t, "", "profile", "show")
	if code != 0 {
		t.Fatalf("code %d: %s", code, out)
	}
	var r showResult
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatal(err)
	}
	if r.Saved || len(r.Missing) == 0 {
		t.Fatalf("want unsaved with missing answers, got %+v", r)
	}
	if r.Profile.Approval.Submit != "need" || r.Profile.Links.Glassdoor != "home" {
		t.Fatalf("defaults not applied: %+v", r.Profile)
	}
}

func TestSaveThenShow(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SLOPAPPLY_DATA", dir)
	if code, out := call(t, good, "profile", "save"); code != 0 {
		t.Fatalf("save failed: %s", out)
	}
	fi, err := os.Stat(filepath.Join(dir, "profile.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("profile perms %v, want 0600", fi.Mode().Perm())
	}
	_, out := call(t, "", "profile", "show")
	var r showResult
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatal(err)
	}
	if !r.Saved || len(r.Missing) != 0 || r.Profile.Search.Titles[0] != "Senior Go Engineer" {
		t.Fatalf("unexpected: %+v", r)
	}
	if r.Profile.Pace.DailyCap != 10 { // unspecified settings keep defaults
		t.Fatalf("daily cap %d", r.Profile.Pace.DailyCap)
	}
}

func TestSaveRefusesIncompleteOrMisspelled(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SLOPAPPLY_DATA", dir)
	cases := map[string]string{
		"no pay":         "search:\n  titles: [x]\n  employment: [contract]\n  workplace: [remote]\n",
		"office no city": "search:\n  titles: [x]\n  pay: {hourly_min: 80}\n  employment: [contract]\n  workplace: [office]\n",
		"bad option":     "search:\n  titles: [x]\n  pay: {hourly_min: 80}\n  employment: [gig]\n  workplace: [remote]\n",
		"typo key":       "search:\n  title: [x]\n",
	}
	for name, in := range cases {
		if code, out := call(t, in, "profile", "save"); code == 0 || !strings.Contains(out, "problems") {
			t.Errorf("%s: want refusal, got %d %s", name, code, out)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "profile.yaml")); !os.IsNotExist(err) {
		t.Fatal("a refused profile was written")
	}
}

// An agent saves what it was shown, so show's JSON must round-trip through save.
func TestShowOutputRoundTripsThroughSave(t *testing.T) {
	t.Setenv("SLOPAPPLY_DATA", t.TempDir())
	if code, out := call(t, good, "profile", "save"); code != 0 {
		t.Fatal(out)
	}
	_, out := call(t, "", "profile", "show")
	var r struct {
		Profile json.RawMessage `json:"profile"`
	}
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatal(err)
	}
	// JSON is valid YAML, so the profile object can be piped straight back.
	if code, out := call(t, string(r.Profile), "profile", "save"); code != 0 {
		t.Fatalf("show output refused by save: %s", out)
	}
}
