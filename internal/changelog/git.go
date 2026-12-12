package changelog

import (
	"bytes"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

// tagPattern is the form of a release tag. Only such tags are passed to git.
var tagPattern = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)

// ForTag returns the commits of the release tag in the repository at dir, in
// chronological order, and the previous release tag. The commits are those
// after the previous release tag, or all of them for the first release.
// previous is empty for a first release.
func ForTag(dir, tag string) (commits []Commit, previous string, err error) {
	if !tagPattern.MatchString(tag) {
		return nil, "", fmt.Errorf("%q is not a release tag like v1.2.3", tag)
	}
	previous, err = previousTag(dir, tag)
	if err != nil {
		return nil, "", err
	}
	rangeSpec := tag
	if previous != "" {
		rangeSpec = previous + ".." + tag
	}
	out, err := git(dir, "log", "--reverse", "--no-merges", "--format=%h%x00%s", rangeSpec)
	if err != nil {
		return nil, "", err
	}
	return parseLog(out), previous, nil
}

// previousTag is the highest release tag before tag in tag's history.
func previousTag(dir, tag string) (string, error) {
	out, err := git(dir, "tag", "--merged", tag, "--list", "v[0-9]*", "--sort=-v:refname")
	if err != nil {
		return "", err
	}
	for _, name := range strings.Fields(out) {
		if name != tag && tagPattern.MatchString(name) {
			return name, nil
		}
	}
	return "", nil
}

// parseLog reads the output of git log --format=%h%x00%s.
func parseLog(out string) []Commit {
	var commits []Commit
	for _, line := range strings.Split(out, "\n") {
		hash, subject, found := strings.Cut(line, "\x00")
		if found {
			commits = append(commits, Commit{Hash: hash, Subject: subject})
		}
	}
	return commits
}

func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...) //nolint:gosec // G204: the arguments are fixed words and a tag checked against tagPattern.
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}
