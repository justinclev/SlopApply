package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func makeDocx(t *testing.T, path string) {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("word/document.xml")
	w.Write([]byte(`<?xml version="1.0"?><w:document xmlns:w="x"><w:body>` +
		`<w:p><w:r><w:t>Justin Example</w:t></w:r></w:p>` +
		`<w:p><w:r><w:t>Senior Engineer</w:t></w:r><w:r><w:tab/></w:r><w:r><w:t>2021 - present</w:t></w:r></w:p>` +
		`</w:body></w:document>`))
	zw.Close()
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestResumeImportShowText(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SLOPAPPLY_DATA", dir)
	src := filepath.Join(t.TempDir(), "My Resume.docx")
	makeDocx(t, src)
	if code, out := call(t, "", "resume", "import", src); code != 0 {
		t.Fatalf("import: %s", out)
	}
	fi, err := os.Stat(filepath.Join(dir, "resume.docx"))
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("resume.docx missing or wrong perms: %v %v", err, fi)
	}
	_, out := call(t, "", "resume", "show")
	var info struct {
		Saved  bool   `json:"saved"`
		File   string `json:"file"`
		SHA256 string `json:"sha256"`
	}
	if err := json.Unmarshal([]byte(out), &info); err != nil || !info.Saved || info.File != "resume.docx" || len(info.SHA256) != 64 {
		t.Fatalf("show: %v %s", err, out)
	}
	_, txt := call(t, "", "resume", "text")
	if !strings.Contains(txt, "Justin Example") || !strings.Contains(txt, "Senior Engineer\t2021 - present") {
		t.Fatalf("text: %q", txt)
	}
}

func TestResumeRefusals(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SLOPAPPLY_DATA", dir)
	tmp := t.TempDir()
	pdf := filepath.Join(tmp, "r.pdf")
	os.WriteFile(pdf, []byte("%PDF"), 0o644)
	bad := filepath.Join(tmp, "bad.docx")
	os.WriteFile(bad, []byte("not a zip"), 0o644)
	empty := filepath.Join(tmp, "e.txt")
	os.WriteFile(empty, nil, 0o644)
	for name, p := range map[string]string{"pdf": pdf, "bad docx": bad, "empty": empty, "missing": filepath.Join(tmp, "nope.txt")} {
		if code, _ := call(t, "", "resume", "import", p); code == 0 {
			t.Errorf("%s: want refusal", name)
		}
	}
	if m, _ := filepath.Glob(filepath.Join(dir, "resume.*")); len(m) != 0 {
		t.Fatalf("a refused resume was saved: %v", m)
	}
	if code, _ := call(t, "", "resume", "text"); code == 0 {
		t.Fatal("text with no resume should fail")
	}
}

func TestReplacingResumeLeavesOnlyOne(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SLOPAPPLY_DATA", dir)
	tmp := t.TempDir()
	d := filepath.Join(tmp, "a.docx")
	makeDocx(t, d)
	txt := filepath.Join(tmp, "b.txt")
	os.WriteFile(txt, []byte("plain resume"), 0o644)
	call(t, "", "resume", "import", d)
	if code, out := call(t, "", "resume", "import", txt); code != 0 {
		t.Fatal(out)
	}
	if m, _ := filepath.Glob(filepath.Join(dir, "resume.*")); len(m) != 1 {
		t.Fatalf("want one resume file, got %v", m)
	}
}

const goodFacts = `facts:
  - id: F001
    type: role
    employer: Acme
    title: Senior Engineer
    start: "2021-03"
    end: present
    text: Senior Engineer at Acme.
    source: resume
  - id: F002
    type: achievement
    employer: Acme
    title: Senior Engineer
    start: "2021-03"
    text: Built the billing service in Go.
    source: resume
    confirmed: true
  - id: F003
    type: skill
    text: Go
`

func TestFactsSaveShow(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SLOPAPPLY_DATA", dir)
	if code, out := call(t, goodFacts, "facts", "save"); code != 0 {
		t.Fatal(out)
	}
	_, out := call(t, "", "facts", "show")
	var r factsShowResult
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatal(err)
	}
	if !r.Saved || r.Total != 3 || r.Confirmed != 1 || len(r.Problems) != 0 {
		t.Fatalf("show: %+v", r)
	}
}

func TestFactsRefusals(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SLOPAPPLY_DATA", dir)
	cases := map[string]string{
		"empty":            "facts: []\n",
		"duplicate id":     "facts:\n  - {id: F1, type: skill, text: Go}\n  - {id: F1, type: skill, text: SQL}\n",
		"bad type":         "facts:\n  - {id: F1, type: hobby, text: x}\n",
		"no text":          "facts:\n  - {id: F1, type: skill}\n",
		"achievement bare": "facts:\n  - {id: F1, type: achievement, text: Cut costs 30%}\n",
		"typo key":         "facts:\n  - {id: F1, type: skill, txt: Go}\n",
	}
	for name, in := range cases {
		if code, out := call(t, in, "facts", "save"); code == 0 || !strings.Contains(out, "problems") {
			t.Errorf("%s: want refusal, got %d %s", name, code, out)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "facts.yaml")); !os.IsNotExist(err) {
		t.Fatal("a refused fact bank was written")
	}
}

func TestClaimsCheckCommand(t *testing.T) {
	t.Setenv("SLOPAPPLY_DATA", t.TempDir())
	if code, out := call(t, "facts:\n  - {id: F1, type: skill, text: Go, confirmed: true}\n", "facts", "save"); code != 0 {
		t.Fatal(out)
	}
	ok := "lines:\n  - {text: Go, facts: [F1], kind: skill}\n"
	if code, out := call(t, ok, "claims", "check"); code != 0 || !strings.Contains(out, `"ok": true`) {
		t.Fatalf("good doc: %d %s", code, out)
	}
	bad := "lines:\n  - {text: Rust, facts: [F1], kind: skill}\n"
	if code, out := call(t, bad, "claims", "check"); code == 0 || !strings.Contains(out, "not a confirmed skill") {
		t.Fatalf("bad doc: %d %s", code, out)
	}
	if code, _ := call(t, ok, "claims", "check", "--max-words", "0"); code == 0 {
		t.Fatal("a zero word limit must be refused")
	}
	if code, out := call(t, "lines:\n  - {txt: x}\n", "claims", "check"); code == 0 || !strings.Contains(out, "Could not read") {
		t.Fatalf("typo key: %d %s", code, out)
	}
}

func TestClaimsCheckNeedsFactBank(t *testing.T) {
	t.Setenv("SLOPAPPLY_DATA", t.TempDir())
	if code, out := call(t, "lines: []\n", "claims", "check"); code == 0 || !strings.Contains(out, "no fact bank") {
		t.Fatalf("%d %s", code, out)
	}
}

func TestDraftSave(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SLOPAPPLY_DATA", dir)
	call(t, "facts:\n  - {id: F1, type: skill, text: Go, confirmed: true}\n", "facts", "save")
	ok := "lines:\n  - {text: Go, facts: [F1], kind: skill, section: skills}\n"
	code, out := call(t, ok, "draft", "save", "acme-go-engineer", "resume")
	if code != 0 || !strings.Contains(out, `"sha256"`) {
		t.Fatalf("save: %d %s", code, out)
	}
	fi, err := os.Stat(filepath.Join(dir, "runs", "acme-go-engineer", "resume.yaml"))
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("draft file: %v %v", err, fi)
	}
	// a document that fails the claim check is never saved
	bad := "lines:\n  - {text: Rust, facts: [F1], kind: skill}\n"
	if code, _ := call(t, bad, "draft", "save", "acme-go-engineer", "cover"); code == 0 {
		t.Fatal("a failing document was accepted")
	}
	if _, err := os.Stat(filepath.Join(dir, "runs", "acme-go-engineer", "cover.yaml")); !os.IsNotExist(err) {
		t.Fatal("a failing document was written")
	}
	for _, job := range []string{"../escape", "Has Caps", "", "a/b"} {
		if code, _ := call(t, ok, "draft", "save", job, "resume"); code == 0 {
			t.Errorf("job name %q accepted", job)
		}
	}
	if code, _ := call(t, ok, "draft", "save", "acme", "poem"); code == 0 {
		t.Error("unknown kind accepted")
	}
	if _, err := os.Stat(filepath.Join(dir, "escape")); err == nil {
		t.Fatal("wrote outside runs/")
	}
}

func TestProjectsNeedNoDates(t *testing.T) {
	t.Setenv("SLOPAPPLY_DATA", t.TempDir())
	in := "facts:\n  - {id: F1, type: role, employer: Personal Project, title: GoGuardLib, text: A Go library.}\n" +
		"  - {id: F2, type: achievement, employer: Personal Project, title: GoGuardLib, text: Built it.}\n"
	if code, out := call(t, in, "facts", "save"); code != 0 {
		t.Fatalf("a project without dates was refused: %s", out)
	}
	job := "facts:\n  - {id: F1, type: achievement, employer: Acme, title: Engineer, text: Built it.}\n"
	if code, _ := call(t, job, "facts", "save"); code == 0 {
		t.Fatal("a job achievement without a start date was accepted")
	}
}
