// Package resume stores the user's master resume in the private data folder
// and reads its text, so the fact bank can be drafted from it.
package resume

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var allowed = []string{".docx", ".txt", ".md"}

// Info describes the saved master resume.
type Info struct {
	Saved  bool   `json:"saved"`
	File   string `json:"file,omitempty"`
	Bytes  int    `json:"bytes,omitempty"`
	SHA256 string `json:"sha256,omitempty"`
}

// Import copies the file at src into dir as the master resume, replacing
// any earlier one. Only formats whose text can be read are accepted.
func Import(dir, src string) (Info, error) {
	ext := strings.ToLower(filepath.Ext(src))
	ok := false
	for _, a := range allowed {
		ok = ok || ext == a
	}
	if !ok {
		return Info{}, fmt.Errorf("unsupported file type %q: use .docx, .txt or .md (for a PDF, save a Word copy or paste the text into a .txt file)", ext)
	}
	b, err := os.ReadFile(src)
	if err != nil {
		return Info{}, err
	}
	if len(b) == 0 {
		return Info{}, errors.New("the file is empty")
	}
	if _, err := textOf(ext, b); err != nil {
		return Info{}, fmt.Errorf("could not read the resume text: %w", err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return Info{}, err
	}
	old, _ := filepath.Glob(filepath.Join(dir, "resume.*"))
	dst := filepath.Join(dir, "resume"+ext)
	tmp, err := os.CreateTemp(dir, "resume.*.tmp")
	if err != nil {
		return Info{}, err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return Info{}, err
	}
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return Info{}, err
	}
	if err := tmp.Close(); err != nil {
		return Info{}, err
	}
	if err := os.Rename(tmp.Name(), dst); err != nil {
		return Info{}, err
	}
	for _, o := range old { // a replaced resume of another type must not linger
		if o != dst && !strings.HasSuffix(o, ".tmp") {
			os.Remove(o)
		}
	}
	return describe(dst, b), nil
}

// Show reports the saved resume, if any.
func Show(dir string) (Info, error) {
	p, err := find(dir)
	if errors.Is(err, os.ErrNotExist) {
		return Info{}, nil
	}
	if err != nil {
		return Info{}, err
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return Info{}, err
	}
	return describe(p, b), nil
}

// Text returns the saved resume as plain text.
func Text(dir string) (string, error) {
	p, err := find(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", errors.New("no resume saved yet")
		}
		return "", err
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	return textOf(strings.ToLower(filepath.Ext(p)), b)
}

func find(dir string) (string, error) {
	for _, e := range allowed {
		p := filepath.Join(dir, "resume"+e)
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", os.ErrNotExist
}

func describe(path string, b []byte) Info {
	h := sha256.Sum256(b)
	return Info{Saved: true, File: filepath.Base(path), Bytes: len(b), SHA256: hex.EncodeToString(h[:])}
}

func textOf(ext string, b []byte) (string, error) {
	if ext != ".docx" {
		if !bytes.ContainsAny(b[:min(len(b), 4096)], "\x00") {
			return string(b), nil
		}
		return "", errors.New("the file is not plain text")
	}
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return "", errors.New("not a valid .docx file")
	}
	for _, f := range zr.File {
		if f.Name != "word/document.xml" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return "", err
		}
		defer rc.Close()
		x, err := io.ReadAll(io.LimitReader(rc, 32<<20))
		if err != nil {
			return "", err
		}
		return docxText(x)
	}
	return "", errors.New("the .docx has no document body")
}

// docxText pulls the text out of Word's XML: runs of <w:t> joined, a newline
// at each paragraph end, a tab for <w:tab/>, and a newline for <w:br/>.
func docxText(x []byte) (string, error) {
	d := xml.NewDecoder(bytes.NewReader(x))
	var sb strings.Builder
	inText := false
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "t":
				inText = true
			case "tab":
				sb.WriteByte('\t')
			case "br", "cr":
				sb.WriteByte('\n')
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "t":
				inText = false
			case "p":
				sb.WriteByte('\n')
			}
		case xml.CharData:
			if inText {
				sb.Write(t)
			}
		}
	}
	return strings.TrimSpace(sb.String()), nil
}
