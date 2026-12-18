package render

import (
	"fmt"
	"strings"

	"github.com/justinclev/SlopApply/internal/claims"
	"github.com/justinclev/SlopApply/internal/contact"
)

// Block kinds. Text, Word and PDF are all drawn from the same blocks, so the
// three can never disagree about what the resume says.
const (
	KName    = "name"
	KContact = "contact"
	KSection = "section"
	KHeading = "heading"
	KBullet  = "bullet"
	KPara    = "para"
	KSkills  = "skills" // Label (may be empty) and Text
)

type Block struct {
	Kind  string
	Label string
	Text  string
}

var titles = map[string]string{
	"summary": "SUMMARY", "skills": "SKILLS", "experience": "EXPERIENCE",
	"projects": "PROJECTS", "education": "EDUCATION & ACHIEVEMENTS", "certifications": "CERTIFICATIONS",
}

// Layout turns a checked resume into blocks: the saved name and contact line
// first, always, then each section in the order it first appears. category
// names the group of a skill fact (empty if the bank has none); skills are
// grouped by it, in the order the tailor put them.
func Layout(c contact.Contact, doc claims.Document, category func(factID string) string) []Block {
	var out []Block
	out = append(out, Block{Kind: KName, Text: c.Name})
	var parts []string
	for _, p := range append([]string{c.Location, c.Phone, c.Email}, c.Links...) {
		if strings.TrimSpace(p) != "" {
			parts = append(parts, p)
		}
	}
	out = append(out, Block{Kind: KContact, Text: strings.Join(parts, " | ")})

	var order []string
	by := map[string][]claims.Line{}
	for _, l := range doc.Lines {
		s := l.Section
		if s == "" {
			s = "other"
		}
		if _, ok := by[s]; !ok {
			order = append(order, s)
		}
		by[s] = append(by[s], l)
	}
	for _, s := range order {
		title := titles[s]
		if title == "" {
			title = strings.ToUpper(s)
		}
		out = append(out, Block{Kind: KSection, Text: title})
		var skills []claims.Line
		for _, l := range by[s] {
			switch {
			case l.Kind == "skill":
				skills = append(skills, l)
			case l.Kind == "heading":
				out = append(out, Block{Kind: KHeading, Text: l.Text})
			case s == "summary":
				out = append(out, Block{Kind: KPara, Text: l.Text})
			default:
				out = append(out, Block{Kind: KBullet, Text: l.Text})
			}
		}
		out = append(out, skillBlocks(skills, category)...)
	}
	return out
}

// LetterLayout lays out a cover letter: the saved name and contact line, then
// each line as its own paragraph.
func LetterLayout(c contact.Contact, doc claims.Document) []Block {
	bs := Layout(c, claims.Document{}, nil)
	for _, l := range doc.Lines {
		bs = append(bs, Block{Kind: KPara, Text: l.Text})
	}
	return append(bs, Block{Kind: KPara, Text: c.Name}) // signed with the saved name
}

func skillBlocks(skills []claims.Line, category func(string) string) []Block {
	if len(skills) == 0 {
		return nil
	}
	var cats []string
	items := map[string][]string{}
	for _, l := range skills {
		cat := ""
		if category != nil && len(l.Facts) > 0 {
			cat = category(l.Facts[0])
		}
		if _, ok := items[cat]; !ok {
			cats = append(cats, cat)
		}
		items[cat] = append(items[cat], l.Text)
	}
	var out []Block
	for _, cat := range cats {
		out = append(out, Block{Kind: KSkills, Label: cat, Text: strings.Join(items[cat], ", ")})
	}
	return out
}

// Lines is the text of every block, in order. It is what a reader sees, and
// what the Word and PDF files are checked against.
func Lines(bs []Block) []string {
	var out []string
	for _, b := range bs {
		if b.Kind == KSkills && b.Label != "" {
			out = append(out, b.Label+": "+b.Text)
		} else if b.Kind == KBullet {
			out = append(out, "• "+b.Text)
		} else {
			out = append(out, b.Text)
		}
	}
	return out
}

// PlainText is the layout as the user reads it in the terminal.
func PlainText(bs []Block) string {
	var sb strings.Builder
	for _, b := range bs {
		switch b.Kind {
		case KName, KContact:
			fmt.Fprintf(&sb, "%s\n", b.Text)
		case KSection:
			fmt.Fprintf(&sb, "\n%s\n", b.Text)
		case KBullet:
			fmt.Fprintf(&sb, "  • %s\n", b.Text)
		case KSkills:
			if b.Label != "" {
				fmt.Fprintf(&sb, "%s: %s\n", b.Label, b.Text)
			} else {
				fmt.Fprintf(&sb, "%s\n", b.Text)
			}
		default:
			fmt.Fprintf(&sb, "%s\n", b.Text)
		}
	}
	return sb.String()
}

// Markdown is the layout for reading in a chat: the name as a title, section
// headings, bold job and project headings, bullets and grouped skills.
func Markdown(bs []Block) string {
	var sb strings.Builder
	for _, b := range bs {
		switch b.Kind {
		case KName:
			fmt.Fprintf(&sb, "# %s\n\n", b.Text)
		case KContact:
			fmt.Fprintf(&sb, "%s\n\n", b.Text)
		case KSection:
			fmt.Fprintf(&sb, "\n---\n\n## %s\n\n", b.Text)
		case KHeading:
			fmt.Fprintf(&sb, "\n**%s**\n\n", b.Text)
		case KBullet:
			fmt.Fprintf(&sb, "- %s\n", b.Text)
		case KSkills:
			if b.Label != "" {
				fmt.Fprintf(&sb, "**%s:** %s\n\n", b.Label, b.Text)
			} else {
				fmt.Fprintf(&sb, "%s\n\n", b.Text)
			}
		default:
			fmt.Fprintf(&sb, "%s\n\n", b.Text)
		}
	}
	return sb.String()
}
