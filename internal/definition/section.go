package definition

import (
	"regexp"
	"slices"
	"strings"

	"github.com/replworks/repl-cli/internal/docline"
)

var (
	quotedText     = regexp.MustCompile(`"([^"]+)"`)
	sectionTitle   = regexp.MustCompile(`^#{2,3} (.+)$`)
	architectureID = "ARCHITECTURE.md"
)

// SectionID is the id under which a section reference is printed.
func SectionID(title string) string {
	return architectureID + ` "` + title + `"`
}

// SectionReferences returns the distinct texts in double quotes that follow
// `ARCHITECTURE.md` on a line of excerpt, outside fenced code blocks, trimmed,
// in first-reference order.
func SectionReferences(excerpt string) []string {
	var titles []string
	for _, line := range docline.Classify(excerpt) {
		if line.InsideFence {
			continue
		}
		at := strings.Index(line.Text, architectureID)
		if at < 0 {
			continue
		}
		for _, match := range quotedText.FindAllStringSubmatch(line.Text[at:], -1) {
			title := strings.TrimSpace(match[1])
			if title != "" && !slices.Contains(titles, title) {
				titles = append(titles, title)
			}
		}
	}

	return titles
}

// FindSection returns the section of the first heading of level 2 or 3 whose
// title equals title, up to the next heading of level 1 to 3.
func FindSection(title, text string) (Excerpt, bool) {
	lines := docline.Classify(text)
	for i, line := range lines {
		if line.InsideFence {
			continue
		}
		match := sectionTitle.FindStringSubmatch(line.Text)
		if match == nil || strings.TrimSpace(match[1]) != title {
			continue
		}

		excerpt := Excerpt{ID: SectionID(title), Path: ArchitecturePath, Line: line.Number, Lines: []string{line.Text}}
		excerpt.Lines = append(excerpt.Lines, sectionBody(lines[i+1:])...)

		return excerpt, true
	}

	return Excerpt{}, false
}
