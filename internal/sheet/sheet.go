// Package sheet parses the text of one cheat sheet into entries.
//
// A sheet is a list of blocks separated by blank lines. In each block of two
// or more lines, the last line is the command and the lines above it are its
// comment. Blocks of a single line are not entries and are ignored. The
// format is described in docs/legacy/sheet-format.md.
package sheet

import "strings"

// byteOrderMark is the UTF-8 BOM that some Windows editors put first in a file.
const byteOrderMark = "\uFEFF"

// Entry is one command with the comment that explains it.
type Entry struct {
	// Comment is the explanation, on one line. It is empty when the sheet
	// gives the command a bare "#" line.
	Comment string
	// Command is the text to paste. It is never empty.
	Command string
}

// Parse returns the entries of a sheet, in file order. It never fails: text
// that does not follow the format is skipped.
func Parse(text string) []Entry {
	text = strings.TrimPrefix(text, byteOrderMark)
	var entries []Entry
	for _, block := range splitBlocks(normalizeNewlines(text)) {
		if entry, ok := parseBlock(block); ok {
			entries = append(entries, entry)
		}
	}
	return entries
}

// normalizeNewlines converts Windows and old Mac line endings to "\n".
func normalizeNewlines(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	return strings.ReplaceAll(text, "\r", "\n")
}

// splitBlocks groups consecutive non-blank lines. A line that holds only
// white space is blank.
func splitBlocks(text string) [][]string {
	var blocks [][]string
	var current []string
	for _, line := range strings.Split(text, "\n") {
		if isBlank(line) {
			if current != nil {
				blocks = append(blocks, current)
				current = nil
			}
			continue
		}
		current = append(current, line)
	}
	if current != nil {
		blocks = append(blocks, current)
	}
	return blocks
}

func isBlank(line string) bool {
	return strings.TrimSpace(line) == ""
}

// parseBlock turns the lines of one block into an entry. It reports false for
// a single-line block, which has no command.
func parseBlock(lines []string) (Entry, bool) {
	if len(lines) < 2 {
		return Entry{}, false
	}
	last := len(lines) - 1
	return Entry{
		Comment: joinComment(lines[:last]),
		Command: strings.TrimSpace(lines[last]),
	}, true
}

// joinComment cleans each comment line and joins them into one sentence-like
// line. Lines that end up empty, such as a bare "#", are dropped.
func joinComment(lines []string) string {
	var comment strings.Builder
	for _, line := range lines {
		text := stripCommentMarker(line)
		if text == "" {
			continue
		}
		if comment.Len() > 0 {
			comment.WriteString(separatorAfter(comment.String()))
		}
		comment.WriteString(text)
	}
	return comment.String()
}

// stripCommentMarker removes the white space and the leading "#" characters
// of a comment line. A "#" inside the line is kept, so "use C# here" survives.
func stripCommentMarker(line string) string {
	line = strings.TrimSpace(line)
	line = strings.TrimLeft(line, "#")
	return strings.TrimSpace(line)
}

// separatorAfter returns what joins the next comment line to text: a space if
// text already ends a sentence, otherwise a period and a space.
func separatorAfter(text string) string {
	if strings.HasSuffix(text, ".") || strings.HasSuffix(text, "!") || strings.HasSuffix(text, "?") {
		return " "
	}
	return ". "
}
