package api

import "github.com/sym01/htmlsanitizer"

// tableAttrs lists the presentational attributes that HTML emails commonly
// rely on for layout, keyed by the tag they apply to.
var tableAttrs = map[string][]string{
	"table":    {"align", "width", "height", "bgcolor", "border", "cellpadding", "cellspacing"},
	"thead":    {"align", "valign"},
	"tbody":    {"align", "valign"},
	"tfoot":    {"align", "valign"},
	"tr":       {"align", "valign", "bgcolor", "height"},
	"td":       {"align", "valign", "width", "height", "bgcolor"},
	"th":       {"align", "valign", "width", "height", "bgcolor"},
	"col":      {"align", "valign", "width"},
	"colgroup": {"align", "valign", "width"},
}

func newEmailSanitizer() *htmlsanitizer.HTMLSanitizer {
	s := htmlsanitizer.NewHTMLSanitizer()
	s.GlobalAttr = []string{"style", "class", "id"}

	// Disallowed tags are removed but their text is kept, so the title would
	// otherwise show up as text at the top of the message.
	s.NonHTMLTags = append(s.NonHTMLTags, &htmlsanitizer.Tag{Name: "title"})

	for name, attrs := range tableAttrs {
		if tag := s.FindTag(name); tag != nil {
			tag.Attr = append(tag.Attr, attrs...)
		}
	}

	return s
}
