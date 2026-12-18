// Package render turns a checked document into the text the user approves.
package render

import (
	"fmt"
	"strings"

	"github.com/justinclev/SlopApply/internal/claims"
	"github.com/justinclev/SlopApply/internal/contact"
)

var titles = map[string]string{
	"summary": "SUMMARY", "skills": "SKILLS", "experience": "EXPERIENCE",
	"projects": "PROJECTS", "education": "EDUCATION & ACHIEVEMENTS", "certifications": "CERTIFICATIONS",
}

// ResumeText lays out a resume: the saved name and contact line first, always,
// then each section in the order it first appears, skills as one list.
func ResumeText(c contact.Contact, doc claims.Document) string {
	var sb strings.Builder
	sb.WriteString(c.Name + "\n")
	var parts []string
	for _, p := range append([]string{c.Location, c.Phone, c.Email}, c.Links...) {
		if strings.TrimSpace(p) != "" {
			parts = append(parts, p)
		}
	}
	sb.WriteString(strings.Join(parts, " | ") + "\n")

	var order []string
	bySection := map[string][]claims.Line{}
	for _, l := range doc.Lines {
		s := l.Section
		if s == "" {
			s = "other"
		}
		if _, ok := bySection[s]; !ok {
			order = append(order, s)
		}
		bySection[s] = append(bySection[s], l)
	}
	for _, s := range order {
		title := titles[s]
		if title == "" {
			title = strings.ToUpper(s)
		}
		fmt.Fprintf(&sb, "\n%s\n", title)
		var skills []string
		for _, l := range bySection[s] {
			switch l.Kind {
			case "skill":
				skills = append(skills, l.Text)
			case "heading":
				fmt.Fprintf(&sb, "%s\n", l.Text)
			default:
				if s == "summary" {
					fmt.Fprintf(&sb, "%s\n", l.Text)
				} else {
					fmt.Fprintf(&sb, "  • %s\n", l.Text)
				}
			}
		}
		if len(skills) > 0 {
			fmt.Fprintf(&sb, "%s\n", strings.Join(skills, ", "))
		}
	}
	return sb.String()
}
