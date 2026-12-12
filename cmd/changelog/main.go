// Command changelog prints the release notes of a release tag.
//
//	go run ./cmd/changelog -repo owner/name v0.2.0
//
// The release workflow uses it for the body of the draft release.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/defmsy/alfred-cheat-next/internal/changelog"
)

func main() {
	repo := flag.String("repo", "", "GitHub repository, owner/name, for the comparison link")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: changelog [-repo owner/name] vX.Y.Z")
		os.Exit(2)
	}
	tag := flag.Arg(0)

	commits, previous, err := changelog.ForTag(".", tag)
	if err != nil {
		fmt.Fprintln(os.Stderr, "changelog:", err)
		os.Exit(1)
	}
	fmt.Print(changelog.Render(commits))
	if link := comparisonLink(*repo, previous, tag); link != "" {
		fmt.Printf("\n**Full changelog**: %s\n", link)
	}
}

// comparisonLink points to all changes of the release on GitHub.
func comparisonLink(repo, previous, tag string) string {
	switch {
	case repo == "":
		return ""
	case previous == "":
		return fmt.Sprintf("https://github.com/%s/commits/%s", repo, tag)
	default:
		return fmt.Sprintf("https://github.com/%s/compare/%s...%s", repo, previous, tag)
	}
}
