package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

// outboxDir is where approved files are copied so a browser extension that may
// only upload from the session's own folders can attach them. By default it is
// outbox/ in the project folder, the one place every session can share, and it
// is kept out of git (see ensureIgnored). SLOPAPPLY_OUTBOX overrides it, for a
// folder outside the project that the session has been given access to.
func outboxDir() string {
	if d := os.Getenv("SLOPAPPLY_OUTBOX"); d != "" {
		return d
	}
	wd, _ := os.Getwd()
	return filepath.Join(wd, "outbox")
}

// ensureIgnored refuses to stage into a folder git would commit. Files staged
// here are a resume and cover letter, which must never reach the repository.
func ensureIgnored(folder string) error {
	probe := filepath.Join(folder, "x")
	cmd := exec.Command("git", "-C", filepath.Dir(folder), "check-ignore", "-q", probe)
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && ee.ExitCode() == 1 {
			return fmt.Errorf("%s is not ignored by git, so staging a resume there could end up in a commit. Add it to .gitignore first.", folder)
		}
		// not a git repository, or git is missing: nothing can be committed from here
	}
	return nil
}

var stageable = []string{"resume.docx", "resume.pdf", "cover.docx", "cover.pdf"}

func stageCmd(args []string, stdout, stderr io.Writer) int {
	refuse := func(msg string) int {
		writeJSON(stdout, stderr, saveResult{Problems: []string{msg}})
		return 1
	}
	if len(args) != 2 || (args[0] != "stage" && args[0] != "unstage") {
		return refuse("Use: packet stage|unstage <run>")
	}
	dir, ok := dataDir(stderr)
	if !ok {
		return 1
	}
	run := args[1]
	if !jobNameOK(run) {
		return refuse("Not a valid run name.")
	}
	if err := ensureIgnored(outboxDir()); err != nil {
		return refuse(err.Error())
	}
	dest := filepath.Join(outboxDir(), run)
	if args[0] == "unstage" {
		if err := os.RemoveAll(dest); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return writeJSON(stdout, stderr, saveResult{Saved: true, Problems: []string{}})
	}
	if err := os.MkdirAll(dest, 0o700); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	var copied []string
	for _, f := range stageable {
		b, err := os.ReadFile(runPath(dir, run, f))
		if err != nil {
			continue // only files that were approved and exported
		}
		if err := os.WriteFile(filepath.Join(dest, f), b, 0o600); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		copied = append(copied, filepath.Join(dest, f))
	}
	if len(copied) == 0 {
		return refuse("No exported resume or cover letter for " + run + ". Save and export them first.")
	}
	return writeJSON(stdout, stderr, struct {
		Folder string   `json:"folder"`
		Files  []string `json:"files"`
		Note   string   `json:"note"`
	}{outboxDir(), copied, "The browser can attach these files because they are in the project folder. They are kept out of git. When the application is sent, run: jobctl packet unstage " + run})
}

func jobNameOK(s string) bool {
	if s == "" || len(s) > 64 {
		return false
	}
	for i, r := range s {
		ok := r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || (r == '-' && i > 0)
		if !ok {
			return false
		}
	}
	return true
}
