// Package render turns a checked document into the text the user approves,
// and into the Word and PDF files that are sent.
package render

import (
	"github.com/justinclev/SlopApply/internal/claims"
	"github.com/justinclev/SlopApply/internal/contact"
)

// ResumeText lays out a resume as plain text: the saved name and contact line
// first, always, then each section.
func ResumeText(c contact.Contact, doc claims.Document, category func(string) string) string {
	return PlainText(Layout(c, doc, category))
}
