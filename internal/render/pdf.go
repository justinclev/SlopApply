package render

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/go-pdf/fpdf"
)

// Pdf draws the layout blocks on US Letter in Helvetica. Compression is off so
// the text can be read back and checked; a resume is a few kilobytes anyway.
// It returns the file and its page count.
func Pdf(bs []Block) ([]byte, int, error) {
	p := fpdf.New("P", "mm", "Letter", "")
	p.SetCompression(false)
	p.SetMargins(18, 16, 18)
	p.SetAutoPageBreak(true, 16)
	tr := p.UnicodeTranslatorFromDescriptor("")
	p.AddPage()
	const body, lh = 9.5, 4.3
	w := 210.0 // placeholder, replaced below
	w, _ = p.GetPageSize()
	left, _, right, _ := p.GetMargins()
	width := w - left - right

	for _, b := range bs {
		switch b.Kind {
		case KName:
			p.SetFont("Helvetica", "B", 20)
			p.CellFormat(width, 8.5, tr(b.Text), "", 1, "C", false, 0, "")
		case KContact:
			p.SetFont("Helvetica", "", 8.5)
			p.SetTextColor(102, 102, 102)
			p.MultiCell(width, 4, tr(b.Text), "", "C", false)
			p.SetTextColor(0, 0, 0)
			p.Ln(1.5)
		case KSection:
			if p.GetY() > 250 {
				p.AddPage()
			}
			p.Ln(2.5)
			p.SetFont("Helvetica", "B", 10.5)
			p.SetTextColor(46, 117, 182)
			p.CellFormat(width, 5, tr(b.Text), "", 1, "L", false, 0, "")
			y := p.GetY()
			p.SetDrawColor(46, 117, 182)
			p.SetLineWidth(0.3)
			p.Line(left, y, left+width, y)
			p.SetTextColor(0, 0, 0)
			p.Ln(1.2)
		case KHeading:
			if p.GetY() > 255 {
				p.AddPage()
			}
			p.Ln(1.2)
			p.SetFont("Helvetica", "B", body)
			p.MultiCell(width, lh, tr(b.Text), "", "L", false)
		case KBullet:
			p.SetFont("Helvetica", "", body)
			y := p.GetY()
			p.SetXY(left+2, y)
			p.CellFormat(3, lh, tr("•"), "", 0, "L", false, 0, "")
			p.SetXY(left+5.5, y)
			p.MultiCell(width-5.5, lh, tr(b.Text), "", "L", false)
			p.SetX(left)
		case KSkills:
			p.SetFont("Helvetica", "", body)
			if b.Label != "" {
				p.SetFont("Helvetica", "B", body)
				lab := b.Label + ": "
				lw := p.GetStringWidth(tr(lab))
				y := p.GetY()
				p.CellFormat(lw, lh, tr(lab), "", 0, "L", false, 0, "")
				p.SetFont("Helvetica", "", body)
				p.SetXY(left+lw, y)
				p.SetLeftMargin(left + lw)
				p.MultiCell(width-lw, lh, tr(b.Text), "", "L", false)
				p.SetLeftMargin(left)
				p.SetX(left)
			} else {
				p.MultiCell(width, lh, tr(b.Text), "", "L", false)
			}
		default:
			p.SetFont("Helvetica", "", body)
			p.MultiCell(width, lh, tr(b.Text), "", "L", false)
		}
	}
	var buf bytes.Buffer
	if err := p.Output(&buf); err != nil {
		return nil, 0, err
	}
	return buf.Bytes(), p.PageNo(), nil
}

var tjRe = regexp.MustCompile(`\(((?:\\.|[^\\)])*)\)\s*Tj`)

// PdfText reads back every text string the PDF draws, in order, as the bytes
// of Windows-1252 text, with spaces removed (a wrapped line splits on spaces).
func PdfText(b []byte) string {
	var sb strings.Builder
	for _, m := range tjRe.FindAllSubmatch(b, -1) {
		s := m[1]
		for i := 0; i < len(s); i++ {
			if s[i] == '\\' && i+1 < len(s) {
				i++
			}
			sb.WriteByte(s[i])
		}
	}
	return strings.Join(strings.Fields(sb.String()), "")
}

// Expect is the text a correct PDF should contain for these blocks, in the
// same form PdfText returns.
func PdfExpect(bs []Block) string {
	p := fpdf.New("P", "mm", "Letter", "")
	tr := p.UnicodeTranslatorFromDescriptor("")
	var sb strings.Builder
	for _, b := range bs {
		if b.Kind == KBullet {
			sb.WriteString(tr("•"))
		}
		if b.Kind == KSkills && b.Label != "" {
			sb.WriteString(tr(b.Label + ": "))
		}
		sb.WriteString(tr(b.Text))
	}
	return strings.Join(strings.Fields(sb.String()), "")
}
