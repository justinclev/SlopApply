package render

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"strings"
)

const (
	docFont = "Arial"
	blue    = "2E75B6"
	grey    = "666666"
)

func esc(s string) string {
	var b bytes.Buffer
	xml.EscapeText(&b, []byte(s))
	return b.String()
}

func run(text string, bold bool, sizeHalfPts int, color string) string {
	rpr := `<w:rFonts w:ascii="` + docFont + `" w:hAnsi="` + docFont + `" w:cs="` + docFont + `"/>`
	if bold {
		rpr += `<w:b/>`
	}
	if color != "" {
		rpr += `<w:color w:val="` + color + `"/>`
	}
	rpr += `<w:sz w:val="` + itoa(sizeHalfPts) + `"/><w:szCs w:val="` + itoa(sizeHalfPts) + `"/>`
	return `<w:r><w:rPr>` + rpr + `</w:rPr><w:t xml:space="preserve">` + esc(text) + `</w:t></w:r>`
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var d []byte
	for ; n > 0; n /= 10 {
		d = append([]byte{byte('0' + n%10)}, d...)
	}
	return string(d)
}

func para(ppr, runs string) string { return `<w:p><w:pPr>` + ppr + `</w:pPr>` + runs + `</w:p>` }

// Docx builds a Word file from the layout blocks. It uses only direct
// formatting, so it opens the same in Word, Pages and Google Docs.
func Docx(bs []Block) ([]byte, error) {
	var body strings.Builder
	for _, b := range bs {
		switch b.Kind {
		case KName:
			body.WriteString(para(`<w:jc w:val="center"/><w:spacing w:after="40"/>`, run(b.Text, true, 40, "")))
		case KContact:
			body.WriteString(para(`<w:jc w:val="center"/><w:spacing w:after="120"/>`, run(b.Text, false, 18, grey)))
		case KSection:
			body.WriteString(para(`<w:keepNext/><w:pBdr><w:bottom w:val="single" w:sz="6" w:space="1" w:color="`+blue+`"/></w:pBdr><w:spacing w:before="160" w:after="60"/>`,
				run(b.Text, true, 22, blue)))
		case KHeading:
			body.WriteString(para(`<w:keepNext/><w:spacing w:before="80" w:after="20"/>`, run(b.Text, true, 19, "")))
		case KBullet:
			body.WriteString(para(`<w:spacing w:after="20"/><w:ind w:left="360" w:hanging="200"/>`, run("• ", false, 19, "")+run(b.Text, false, 19, "")))
		case KSkills:
			r := ""
			if b.Label != "" {
				r = run(b.Label+": ", true, 19, "")
			}
			body.WriteString(para(`<w:spacing w:after="20"/>`, r+run(b.Text, false, 19, "")))
		default:
			body.WriteString(para(`<w:spacing w:after="40"/>`, run(b.Text, false, 19, "")))
		}
	}
	document := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>` + body.String() +
		`<w:sectPr><w:pgSz w:w="12240" w:h="15840"/><w:pgMar w:top="1000" w:right="1080" w:bottom="1000" w:left="1080" w:header="500" w:footer="500" w:gutter="0"/></w:sectPr>` +
		`</w:body></w:document>`
	files := []struct{ name, data string }{
		{"[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`},
		{"_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>`},
		{"word/document.xml", document},
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range files {
		w, err := zw.Create(f.name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(f.data)); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// DocxLines reads the paragraphs back out of a Word file, so what was written
// can be compared with what the user approved.
func DocxLines(b []byte) ([]string, error) {
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return nil, err
	}
	for _, f := range zr.File {
		if f.Name != "word/document.xml" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		d := xml.NewDecoder(rc)
		var out []string
		var cur strings.Builder
		in := false
		for {
			tok, err := d.Token()
			if err != nil {
				break
			}
			switch t := tok.(type) {
			case xml.StartElement:
				in = t.Name.Local == "t"
			case xml.EndElement:
				if t.Name.Local == "t" {
					in = false
				}
				if t.Name.Local == "p" {
					out = append(out, cur.String())
					cur.Reset()
				}
			case xml.CharData:
				if in {
					cur.Write(t)
				}
			}
		}
		return out, nil
	}
	return nil, nil
}
