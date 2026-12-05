// Package mark finds UNVERIFIED marks in the heading lines of documents.
package mark

import (
	"strings"

	"github.com/replworks/repl-cli/internal/docline"
)

// Text is the UNVERIFIED text.
const Text = "[UNVERIFIED]"

// Mark is one occurrence of the UNVERIFIED text within a heading line.
type Mark struct {
	Path    string
	Line    int
	Heading string
	// Title is the heading text after its leading '#' characters, with every
	// UNVERIFIED text removed and the rest trimmed.
	Title string
	// End is the line number of the first line after the marked section: the
	// next heading outside a fenced code block with no more '#' characters,
	// or one past the last line.
	End int
}

// Scanner owns the heading and mark definitions.
type Scanner struct{}

// Scan returns the marks of one document in document order.
func (Scanner) Scan(path, text string) []Mark {
	lines := docline.Classify(text)
	var marks []Mark
	for i, line := range lines {
		if line.InsideFence || !isHeading(line.Text) {
			continue
		}
		count := strings.Count(line.Text, Text)
		if count == 0 {
			continue
		}
		title := strings.Join(strings.Fields(strings.ReplaceAll(line.Text[level(line.Text):], Text, "")), " ")
		end := sectionEnd(lines[i+1:], level(line.Text), line.Number)
		for range count {
			marks = append(marks, Mark{Path: path, Line: line.Number, Heading: line.Text, Title: title, End: end})
		}
	}
	return marks
}

// sectionEnd returns the line number of the first heading in rest, outside a
// fenced code block, with at most depth '#' characters, or one past the last
// line when there is none. last is the line number before rest.
func sectionEnd(rest []docline.Line, depth, last int) int {
	for _, line := range rest {
		if !line.InsideFence && isHeading(line.Text) && level(line.Text) <= depth {
			return line.Number
		}
		last = line.Number
	}
	return last + 1
}

// level counts the leading '#' characters of a heading line.
func level(line string) int {
	return len(line) - len(strings.TrimLeft(line, "#"))
}

// isHeading reports whether a line starts with one to six '#' followed by a
// space.
func isHeading(line string) bool {
	hashes := 0
	for hashes < len(line) && line[hashes] == '#' {
		hashes++
	}

	return hashes >= 1 && hashes <= 6 && hashes < len(line) && line[hashes] == ' '
}
