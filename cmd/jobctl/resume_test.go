package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"github.com/justinclev/SlopApply/internal/jobs"
	"os"
	"os/exec"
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
	call(t, "name: Justin Example\nemail: justin@example.com\n", "contact", "save")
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

const bankV1 = `facts:
  - {id: F1, type: summary, text: Senior engineer with 12+ years., confirmed: true}
  - {id: F2, type: skill, text: Go, confirmed: true}
  - {id: F3, type: skill, text: Rust, confirmed: false}
`

func TestFactSaveCannotRemoveOrChangeConfirmedFacts(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SLOPAPPLY_DATA", dir)
	if code, out := call(t, bankV1, "facts", "save"); code != 0 {
		t.Fatal(out)
	}
	read := func() string { b, _ := os.ReadFile(filepath.Join(dir, "facts.yaml")); return string(b) }
	before := read()

	refused := map[string]string{
		"removes the summary":         "facts:\n  - {id: F2, type: skill, text: Go, confirmed: true}\n  - {id: F3, type: skill, text: Rust}\n",
		"removes an unconfirmed fact": "facts:\n  - {id: F1, type: summary, text: Senior engineer with 12+ years., confirmed: true}\n  - {id: F2, type: skill, text: Go, confirmed: true}\n",
		"rewrites a confirmed fact":   "facts:\n  - {id: F1, type: summary, text: A new summary., confirmed: true}\n  - {id: F2, type: skill, text: Go, confirmed: true}\n  - {id: F3, type: skill, text: Rust}\n",
		"unconfirms a fact":           "facts:\n  - {id: F1, type: summary, text: Senior engineer with 12+ years.}\n  - {id: F2, type: skill, text: Go, confirmed: true}\n  - {id: F3, type: skill, text: Rust}\n",
	}
	for name, in := range refused {
		if code, out := call(t, in, "facts", "save"); code == 0 || !strings.Contains(out, "Nothing was saved") {
			t.Errorf("%s: should be refused, got %d %s", name, code, out)
		}
	}
	if read() != before {
		t.Fatal("a refused save changed the fact bank")
	}

	// adding a fact, and editing an unconfirmed one, is fine
	ok := bankV1 + "  - {id: F4, type: skill, text: Python}\n"
	ok = strings.Replace(ok, "text: Rust, confirmed: false", "text: Rust (learning), confirmed: false", 1)
	if code, out := call(t, ok, "facts", "save"); code != 0 {
		t.Fatalf("adding a fact was refused: %s", out)
	}
	// every save keeps the previous bank
	if m, _ := filepath.Glob(filepath.Join(dir, "backups", "facts-*.yaml")); len(m) != 1 {
		t.Fatalf("want one backup, got %v", m)
	}
	// the explicit override works, and still backs up
	drop := "facts:\n  - {id: F1, type: summary, text: Senior engineer with 12+ years., confirmed: true}\n"
	if code, _ := call(t, drop, "facts", "save", "--allow-changes"); code != 0 {
		t.Fatal("--allow-changes was refused")
	}
	if m, _ := filepath.Glob(filepath.Join(dir, "backups", "facts-*.yaml")); len(m) != 2 {
		t.Fatalf("want two backups, got %v", m)
	}
}

const contactYAML = `name: Justin Example
location: Monroe, NC
phone: (803) 555-0100
email: justin@example.com
links: [github.com/justinex, linkedin.com/in/justinex]
`

func TestContactSaveShowKeepsOtherAnswers(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SLOPAPPLY_DATA", dir)
	os.WriteFile(filepath.Join(dir, "answers.yaml"), []byte("start_date: two weeks\n"), 0o600)
	if code, out := call(t, contactYAML, "contact", "save"); code != 0 {
		t.Fatal(out)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "answers.yaml"))
	if !strings.Contains(string(b), "start_date: two weeks") || !strings.Contains(string(b), "justin@example.com") {
		t.Fatalf("answers.yaml lost data or the contact: %s", b)
	}
	_, out := call(t, "", "contact", "show")
	if !strings.Contains(out, `"saved": true`) || !strings.Contains(out, "Monroe, NC") {
		t.Fatalf("show: %s", out)
	}
	for name, in := range map[string]string{
		"no name":   "email: a@b.com\n",
		"bad email": "name: A\nemail: nope\n",
		"typo key":  "name: A\nemail: a@b.com\nphon: 1\n",
	} {
		if code, _ := call(t, in, "contact", "save"); code == 0 {
			t.Errorf("%s: should be refused", name)
		}
	}
}

func TestResumeAlwaysCarriesTheContactLine(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SLOPAPPLY_DATA", dir)
	call(t, "facts:\n  - {id: F1, type: summary, text: Senior engineer., confirmed: true}\n  - {id: F2, type: skill, text: Go, confirmed: true}\n", "facts", "save")
	doc := "lines:\n  - {text: Senior engineer., facts: [F1], section: summary}\n  - {text: Go, facts: [F2], kind: skill, section: skills}\n"

	// with no contact saved, a resume can be neither shown nor saved
	if code, out := call(t, doc, "resume", "preview"); code == 0 || !strings.Contains(out, "contact") {
		t.Fatalf("preview without contact: %d %s", code, out)
	}
	if code, _ := call(t, doc, "draft", "save", "acme", "resume"); code == 0 {
		t.Fatal("a resume was saved with no contact details")
	}
	if _, err := os.Stat(filepath.Join(dir, "runs")); !os.IsNotExist(err) {
		t.Fatal("something was written")
	}

	call(t, contactYAML, "contact", "save")
	code, out := call(t, doc, "resume", "preview")
	if code != 0 {
		t.Fatal(out)
	}
	for _, want := range []string{"Justin Example", "Monroe, NC | (803) 555-0100 | justin@example.com | github.com/justinex | linkedin.com/in/justinex", "SUMMARY", "SKILLS"} {
		if !strings.Contains(out, want) {
			t.Errorf("preview missing %q:\n%s", want, out)
		}
	}
	if !strings.HasPrefix(out, "Justin Example\n") {
		t.Fatalf("the name must come first:\n%s", out)
	}
	if code, o := call(t, doc, "draft", "save", "acme", "resume"); code != 0 {
		t.Fatalf("save with contact: %s", o)
	}
}

func TestResumeExportWritesVerifiedWordAndPdf(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SLOPAPPLY_DATA", dir)
	call(t, "facts:\n  - {id: F1, type: summary, text: Senior engineer., confirmed: true}\n  - {id: F2, type: skill, text: Go, category: Languages, confirmed: true}\n", "facts", "save")
	call(t, contactYAML, "contact", "save")
	doc := "lines:\n  - {text: Senior engineer., facts: [F1], section: summary}\n  - {text: Go, facts: [F2], kind: skill, section: skills}\n"
	if code, _ := call(t, "", "resume", "export", "acme"); code == 0 {
		t.Fatal("export with no approved resume should fail")
	}
	call(t, doc, "draft", "save", "acme", "resume")
	code, out := call(t, "", "resume", "export", "acme")
	if code != 0 {
		t.Fatal(out)
	}
	for _, f := range []string{"resume.docx", "resume.pdf"} {
		if st, err := os.Stat(filepath.Join(dir, "runs", "acme", f)); err != nil || st.Size() == 0 {
			t.Fatalf("%s not written", f)
		}
	}
}

func TestFormPlanCheckGateFlow(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SLOPAPPLY_DATA", dir)
	call(t, contactYAML, "contact", "save")
	run := filepath.Join(dir, "runs", "acme")
	os.MkdirAll(run, 0o700)
	os.WriteFile(filepath.Join(run, "resume.pdf"), []byte("x"), 0o600)
	j, _, _ := jobs.Add(dir, jobs.Job{URL: "https://a.example.com/1", FoundVia: "board search"})

	schema := `{"fields":[{"id":"n","label":"Full name","type":"text","required":true},{"id":"e","label":"Email","type":"email","required":true},
	{"id":"r","label":"Resume","type":"file","accept":".pdf","required":true},{"id":"w","label":"Are you authorized to work in the US?","type":"radio","required":true}]}`
	code, out := call(t, schema, "form", "plan", "acme")
	if code != 0 || !strings.Contains(out, `"needs_you"`) || strings.Contains(out, "Justin Example\",\n      \"status\": \"yours\"") {
		t.Fatalf("plan: %d %s", code, out)
	}
	gate := func() int { c, _ := call(t, "", "form", "gate", "acme", "--job", j.ID); return c }
	if gate() == 0 {
		t.Fatal("gate opened with an open question, no check and no approval")
	}
	if c, _ := call(t, "", "form", "answer", "acme", "n", "x"); c == 0 {
		t.Fatal("a ready field was overwritten")
	}
	call(t, "", "form", "answer", "acme", "w", "Yes", "--remember")
	read := `{"fields":[{"id":"n","value":"Justin Example"},{"id":"e","value":"justin@example.com"},{"id":"r","value":"resume.pdf"},{"id":"w","value":"Yes"}]}`
	if c, o := call(t, read, "form", "check", "acme"); c != 0 {
		t.Fatalf("check: %s", o)
	}
	if gate() == 0 {
		t.Fatal("gate opened before the job was approved")
	}
	jobs.SetStatus(dir, j.ID, "approved")
	if gate() != 0 {
		t.Fatal("gate stayed closed with everything in order")
	}
	// a page that shows something else closes it again
	bad := strings.Replace(read, "justin@example.com", "someone@else.com", 1)
	if c, _ := call(t, bad, "form", "check", "acme"); c == 0 {
		t.Fatal("a wrong value passed the check")
	}
	if gate() == 0 {
		t.Fatal("gate open after a failed check")
	}
	// the answer was remembered for next time, but still has to be confirmed
	call(t, schema, "form", "plan", "acme")
	if _, o := call(t, schema, "form", "plan", "acme"); !strings.Contains(o, `"library"`) {
		t.Fatalf("remembered answer not offered: %s", o)
	}
}

func TestPacketStageCopiesOnlyApprovedFiles(t *testing.T) {
	dir, out := t.TempDir(), t.TempDir()
	t.Setenv("SLOPAPPLY_DATA", dir)
	t.Setenv("SLOPAPPLY_OUTBOX", out)
	run := filepath.Join(dir, "runs", "acme")
	os.MkdirAll(run, 0o700)
	for _, f := range []string{"resume.docx", "resume.pdf", "resume.yaml", "form-plan.json"} {
		os.WriteFile(filepath.Join(run, f), []byte(f), 0o600)
	}
	if code, o := call(t, "", "packet", "stage", "acme"); code != 0 {
		t.Fatal(o)
	}
	got, _ := filepath.Glob(filepath.Join(out, "acme", "*"))
	if len(got) != 2 {
		t.Fatalf("staged %v, want only resume.docx and resume.pdf", got)
	}
	if code, _ := call(t, "", "packet", "stage", "../etc"); code == 0 {
		t.Fatal("a path escape was accepted")
	}
	call(t, "", "packet", "unstage", "acme")
	if _, err := os.Stat(filepath.Join(out, "acme")); err == nil {
		t.Fatal("unstage left files behind")
	}
}

func TestEveryAnswerIsSavedForLater(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SLOPAPPLY_DATA", dir)
	t.Setenv("SLOPAPPLY_OUTBOX", t.TempDir())
	call(t, contactYAML, "contact", "save")
	os.MkdirAll(filepath.Join(dir, "runs", "a"), 0o700)
	os.MkdirAll(filepath.Join(dir, "runs", "b"), 0o700)
	schema := `{"fields":[{"id":"w","label":"Are you authorized to work in the US?","type":"radio","required":true}]}`
	call(t, schema, "form", "plan", "a")
	call(t, "", "form", "answer", "a", "w", "Yes") // no --remember
	_, o := call(t, "", "form", "library")
	if !strings.Contains(o, `"count": 1`) {
		t.Fatalf("answer not saved: %s", o)
	}
	_, o = call(t, schema, "form", "plan", "b")
	if !strings.Contains(o, `"status": "library"`) || !strings.Contains(o, `"value": "Yes"`) {
		t.Fatalf("saved answer not offered on the next form: %s", o)
	}
	if strings.Contains(o, `"needs_you": []`) {
		t.Fatal("a saved answer was filled without the user confirming it")
	}
}

func TestStageRefusesAFolderGitWouldCommit(t *testing.T) {
	repo := t.TempDir()
	if err := exec.Command("git", "-C", repo, "init", "-q").Run(); err != nil {
		t.Skip("git not available")
	}
	dir := t.TempDir()
	t.Setenv("SLOPAPPLY_DATA", dir)
	t.Setenv("SLOPAPPLY_OUTBOX", filepath.Join(repo, "outbox"))
	os.MkdirAll(filepath.Join(dir, "runs", "a"), 0o700)
	os.WriteFile(filepath.Join(dir, "runs", "a", "resume.pdf"), []byte("x"), 0o600)
	if code, o := call(t, "", "packet", "stage", "a"); code == 0 || !strings.Contains(o, "not ignored") {
		t.Fatalf("staged into a folder git would commit: %d %s", code, o)
	}
	os.WriteFile(filepath.Join(repo, ".gitignore"), []byte("outbox/\n"), 0o600)
	if code, o := call(t, "", "packet", "stage", "a"); code != 0 {
		t.Fatalf("refused an ignored folder: %s", o)
	}
}

func TestMultiPageFormAndForget(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SLOPAPPLY_DATA", dir)
	t.Setenv("SLOPAPPLY_OUTBOX", t.TempDir())
	call(t, contactYAML, "contact", "save")
	os.MkdirAll(filepath.Join(dir, "runs", "m"), 0o700)
	j, _, _ := jobs.Add(dir, jobs.Job{URL: "https://a.example.com/m", FoundVia: "board search"})
	jobs.SetStatus(dir, j.ID, "approved")
	p1 := `{"fields":[{"id":"n","label":"Full name","type":"text","required":true}]}`
	p2 := `{"fields":[{"id":"e","label":"Email","type":"email","required":true}]}`
	call(t, p1, "form", "plan", "m", "--page", "1")
	call(t, p2, "form", "plan", "m", "--page", "2")
	gate := func() int { c, _ := call(t, "", "form", "gate", "m", "--job", j.ID); return c }
	if c, o := call(t, `{"fields":[{"id":"n","value":"Justin Example"}]}`, "form", "check", "m", "--page", "1"); c != 0 {
		t.Fatal(o)
	}
	if gate() == 0 {
		t.Fatal("gate opened with page 2 unchecked")
	}
	if c, o := call(t, `{"fields":[{"id":"e","value":"justin@example.com"}]}`, "form", "check", "m", "--page", "2"); c != 0 {
		t.Fatal(o)
	}
	if gate() != 0 {
		t.Fatal("gate stayed closed with both pages checked")
	}
	// re-planning page 1 voids only page 1's check
	call(t, p1, "form", "plan", "m", "--page", "1")
	if gate() == 0 {
		t.Fatal("gate stayed open after page 1 was re-planned")
	}
	// forget one saved answer
	call(t, `{"fields":[{"id":"w","label":"Are you authorized to work?","type":"radio","required":true}]}`, "form", "plan", "m", "--page", "3")
	call(t, "", "form", "answer", "m", "w", "Yes")
	if c, _ := call(t, "", "form", "forget", "Are you authorized to work?"); c != 0 {
		t.Fatal("forget failed")
	}
	if _, o := call(t, "", "form", "library"); !strings.Contains(o, `"count": 0`) {
		t.Fatalf("answer not forgotten: %s", o)
	}
	if c, _ := call(t, "", "form", "forget", "never saved"); c == 0 {
		t.Fatal("forgetting a missing answer succeeded")
	}
}

func TestMarkdownPreviewForChat(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SLOPAPPLY_DATA", dir)
	call(t, "facts:\n  - {id: F1, type: summary, text: Senior engineer., confirmed: true}\n  - {id: F2, type: skill, text: Go, category: Languages, confirmed: true}\n", "facts", "save")
	call(t, contactYAML, "contact", "save")
	doc := "lines:\n  - {text: Senior engineer., facts: [F1], section: summary}\n  - {text: Go, facts: [F2], kind: skill, section: skills}\n"
	_, out := call(t, doc, "resume", "preview", "--markdown")
	for _, want := range []string{"# Justin Example", "## SUMMARY", "## SKILLS", "**Languages:** Go"} {
		if !strings.Contains(out, want) {
			t.Errorf("markdown missing %q:\n%s", want, out)
		}
	}
	cover := "lines:\n  - {text: Dear Hiring Manager, kind: boilerplate}\n  - {text: Sincerely, kind: boilerplate}\n"
	_, out = call(t, cover, "cover", "preview", "--markdown")
	if !strings.HasPrefix(out, "# Justin Example") || !strings.HasSuffix(strings.TrimSpace(out), "Justin Example") {
		t.Fatalf("cover letter not signed with the saved name:\n%s", out)
	}
}

func TestHandoffHoldsTheGateUntilCleared(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SLOPAPPLY_DATA", dir)
	t.Setenv("SLOPAPPLY_OUTBOX", t.TempDir())
	call(t, contactYAML, "contact", "save")
	os.MkdirAll(filepath.Join(dir, "runs", "h"), 0o700)
	j, _, _ := jobs.Add(dir, jobs.Job{URL: "https://a.example.com/h", FoundVia: "company site"})
	jobs.SetStatus(dir, j.ID, "approved")
	call(t, `{"fields":[{"id":"n","label":"Full name","type":"text","required":true}]}`, "form", "plan", "h")
	call(t, `{"fields":[{"id":"n","value":"Justin Example"}]}`, "form", "check", "h")
	gate := func() (int, string) { return call(t, "", "form", "gate", "h", "--job", j.ID) }
	if c, o := gate(); c != 0 {
		t.Fatalf("gate closed with nothing waiting: %s", o)
	}
	if c, _ := call(t, "", "form", "handoff", "h", "Solve the CAPTCHA on page 1"); c != 0 {
		t.Fatal("handoff not recorded")
	}
	if c, o := gate(); c == 0 || !strings.Contains(o, "Solve the CAPTCHA") {
		t.Fatalf("gate open while the user is needed: %s", o)
	}
	call(t, "", "form", "handoff", "h", "--done")
	if c, _ := gate(); c == 0 {
		t.Fatal("gate opened without a fresh check after the user acted")
	}
	call(t, `{"fields":[{"id":"n","value":"Justin Example"}]}`, "form", "check", "h")
	if c, o := gate(); c != 0 {
		t.Fatalf("gate stayed closed after done and a new check: %s", o)
	}
}

const qualityBank = `facts:
  - {id: F001, type: skill, text: Go, confirmed: true}
  - {id: F002, type: achievement, employer: Acme, title: Engineer, start: "2020", text: "Improved the checkout flow.", confirmed: true}
`

func TestGapsCommandRefusesMadeUpTerms(t *testing.T) {
	t.Setenv("SLOPAPPLY_DATA", t.TempDir())
	call(t, qualityBank, "facts", "save")
	in := "posting: |\n  We need Go and Rust.\nterms:\n  - {term: Go, required: true}\n  - {term: Rust}\n  - {term: COBOL}\n"
	code, o := call(t, in, "gaps")
	if code != 0 || !strings.Contains(o, `"covered"`) || !strings.Contains(o, "Rust") || !strings.Contains(o, "COBOL") {
		t.Fatalf("%d %s", code, o)
	}
	var r struct {
		Covered, Gaps []struct{ Term string }
		Ignored       []string
	}
	json.Unmarshal([]byte(o), &r)
	if len(r.Covered) != 1 || r.Covered[0].Term != "Go" || len(r.Gaps) != 1 || r.Gaps[0].Term != "Rust" || len(r.Ignored) != 1 || r.Ignored[0] != "COBOL" {
		t.Fatalf("%+v", r)
	}
	if code, _ := call(t, "terms: []\n", "gaps"); code == 0 {
		t.Fatal("an empty request was accepted")
	}
}

func TestFactsCoachAmendAndAdd(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SLOPAPPLY_DATA", dir)
	call(t, qualityBank, "facts", "save")
	_, o := call(t, "", "facts", "coach")
	if !strings.Contains(o, "F002") || !strings.Contains(o, "no_number") {
		t.Fatalf("coach found nothing: %s", o)
	}
	// changing a confirmed fact needs the user's approval
	if code, o := call(t, "Improved checkout conversion by 12% by simplifying the flow in Go.", "facts", "amend", "F002"); code == 0 || !strings.Contains(o, "--allow-changes") {
		t.Fatalf("a confirmed fact changed without approval: %s", o)
	}
	_, show := call(t, "", "facts", "show")
	if !strings.Contains(show, "Improved the checkout flow.") {
		t.Fatal("the refused change was saved")
	}
	if code, o := call(t, "Improved checkout conversion by 12% by simplifying the flow in Go.", "facts", "amend", "F002", "--allow-changes"); code != 0 || !strings.Contains(o, "Improved the checkout flow.") {
		t.Fatalf("%d %s", code, o)
	}
	if bs, _ := filepath.Glob(filepath.Join(dir, "backups", "facts-*.yaml")); len(bs) < 1 {
		t.Fatalf("amend did not back up the bank: %v", bs)
	}
	_, o = call(t, "", "facts", "coach")
	if strings.Contains(o, "F002:no_number") || strings.Contains(o, `"fact": "F002",\n      "kind": "no_number"`) {
		t.Fatalf("still asking about F002 after it got a number: %s", o)
	}
	if code, _ := call(t, "", "facts", "amend", "F999"); code == 0 {
		t.Fatal("amended a fact that does not exist")
	}
	// add: unconfirmed unless the user said it is true
	code, o := call(t, "{type: skill, text: Rust}", "facts", "add")
	if code != 0 || !strings.Contains(o, `"id": "F003"`) || !strings.Contains(o, `"confirmed": false`) {
		t.Fatalf("%d %s", code, o)
	}
	_, o = call(t, "{type: skill, text: Kubernetes}", "facts", "add", "--confirmed")
	if !strings.Contains(o, `"id": "F004"`) || !strings.Contains(o, `"confirmed": true`) {
		t.Fatal(o)
	}
	if code, _ := call(t, "{id: F001, type: skill, text: X}", "facts", "add"); code == 0 {
		t.Fatal("a caller-chosen id was accepted")
	}
	// dismissing stops a question
	call(t, "", "facts", "coach", "--dismiss", "F003:no_stack")
}

func TestReviewScoreEvalPromptAndGrade(t *testing.T) {
	t.Setenv("SLOPAPPLY_DATA", t.TempDir())
	lazy := "scores: {support: 2, keywords: 2, first_screen: 2, impact: 2, concision: 2, authenticity: 2}\ncomments: []\n"
	code, o := call(t, lazy, "review", "score", "--mode", "resume")
	if code != 0 || !strings.Contains(o, `"ready": true`) || !strings.Contains(o, `"total": 12`) {
		t.Fatalf("%d %s", code, o)
	}
	if code, _ := call(t, "scores: {support: 2}\n", "review", "score", "--mode", "resume"); code == 0 {
		t.Fatal("an incomplete review was accepted")
	}
	c := "../../evals/reviewer/02-stronger-verb.yaml"
	_, p := call(t, "", "review", "eval-prompt", c)
	if !strings.Contains(p, "Led the migration") || !strings.Contains(p, "Code signals") {
		t.Fatalf("prompt: %s", p)
	}
	code, o = call(t, lazy, "review", "grade", c)
	if code == 0 || !strings.Contains(o, "should have been flagged") {
		t.Fatalf("a reviewer that approves everything passed: %s", o)
	}
	good := "scores: {support: 1, keywords: 2, first_screen: 2, impact: 2, concision: 2, authenticity: 2}\ncomments:\n  - {line: 7, dimension: support, blocking: true, issue: \"Says Led but F4 says Helped.\"}\n"
	if code, o := call(t, good, "review", "grade", c); code != 0 || !strings.Contains(o, `"passed": true`) {
		t.Fatalf("%d %s", code, o)
	}
}

func TestReviewSignalsCommand(t *testing.T) {
	t.Setenv("SLOPAPPLY_DATA", t.TempDir())
	call(t, qualityBank, "facts", "save")
	in := "posting: We thrive in a fast-paced collaborative environment daily.\nlines:\n  - {text: \"Improved the checkout flow in a fast-paced collaborative environment.\", facts: [F002]}\n"
	code, o := call(t, in, "review", "signals", "--mode", "resume")
	if code != 0 || !strings.Contains(o, "copied_from_posting") || !strings.Contains(o, "fast-paced collaborative environment") {
		t.Fatalf("%d %s", code, o)
	}
}
