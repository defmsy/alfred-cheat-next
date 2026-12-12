// Package changelog turns commit subjects into release notes.
//
// Subjects follow Conventional Commits: "type(scope): description", with a "!"
// before the colon for a breaking change. Commits are grouped by type.
package changelog

import (
	"fmt"
	"regexp"
	"strings"
)

// Commit is one commit of a release.
type Commit struct {
	Hash    string
	Subject string
}

// groups lists the commit types in the order of their sections. Types that are
// not listed, and subjects that are not conventional, go under otherHeading.
var groups = []struct{ commitType, heading string }{
	{"feat", "Features"},
	{"fix", "Fixes"},
	{"perf", "Performance"},
	{"refactor", "Refactoring"},
	{"docs", "Documentation"},
	{"test", "Tests"},
	{"build", "Build"},
	{"ci", "CI and release"},
	{"chore", "Maintenance"},
}

const (
	breakingHeading = "Breaking changes"
	otherHeading    = "Other changes"
)

var subjectPattern = regexp.MustCompile(`^(\w+)(?:\(([^)]*)\))?(!)?: (.+)$`)

// parsed is a subject split into its parts.
type parsed struct {
	commitType  string // empty when the subject is not conventional
	scope       string
	breaking    bool
	description string
}

func parse(subject string) parsed {
	match := subjectPattern.FindStringSubmatch(subject)
	if match == nil {
		return parsed{description: subject}
	}
	return parsed{
		commitType:  match[1],
		scope:       match[2],
		breaking:    match[3] == "!",
		description: match[4],
	}
}

// Render returns Markdown release notes for commits, which must be in
// chronological order. Sections appear in a fixed order and entries keep the
// order of commits. Breaking changes come first and are also listed under
// their own type.
func Render(commits []Commit) string {
	if len(commits) == 0 {
		return "No changes since the previous release.\n"
	}

	sections := map[string][]string{}
	for _, commit := range commits {
		p := parse(commit.Subject)
		line := entryLine(p, commit.Hash)
		if p.breaking {
			sections[breakingHeading] = append(sections[breakingHeading], line)
		}
		heading := headingFor(p.commitType)
		sections[heading] = append(sections[heading], line)
	}

	var notes strings.Builder
	headings := []string{breakingHeading}
	for _, group := range groups {
		headings = append(headings, group.heading)
	}
	headings = append(headings, otherHeading)
	for _, heading := range headings {
		if lines := sections[heading]; len(lines) > 0 {
			fmt.Fprintf(&notes, "### %s\n\n%s\n\n", heading, strings.Join(lines, "\n"))
		}
	}
	return strings.TrimRight(notes.String(), "\n") + "\n"
}

func headingFor(commitType string) string {
	for _, group := range groups {
		if group.commitType == commitType {
			return group.heading
		}
	}
	return otherHeading
}

// entryLine is a bullet such as "- **parser:** handle CRLF (abc1234)". GitHub
// turns the short hash into a link.
func entryLine(p parsed, hash string) string {
	line := "- "
	if p.commitType == "" || headingFor(p.commitType) == otherHeading {
		// Keep the original wording: the type is part of the information.
		line += p.originalText()
	} else {
		if p.scope != "" {
			line += "**" + p.scope + ":** "
		}
		line += p.description
	}
	if hash != "" {
		line += " (" + hash + ")"
	}
	return line
}

// originalText rebuilds the subject of a commit that has no section of its own.
func (p parsed) originalText() string {
	if p.commitType == "" {
		return p.description
	}
	text := p.commitType
	if p.scope != "" {
		text += "(" + p.scope + ")"
	}
	if p.breaking {
		text += "!"
	}
	return text + ": " + p.description
}
