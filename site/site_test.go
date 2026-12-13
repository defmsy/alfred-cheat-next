// Package site holds the project's home page, published with GitHub Pages.
// The files are plain HTML and CSS; this package only tests them.
package site

import (
	"image/png"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func readFile(t *testing.T, name string) string {
	t.Helper()
	content, err := os.ReadFile(name) //nolint:gosec // G304: the names are fixed files of this directory.
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

var commentPattern = regexp.MustCompile(`(?s)<!--.*?-->`)

// livePage is index.html without comments, so that a commented-out block (such
// as the screenshot slot) is not counted as part of the page.
func livePage(t *testing.T) string {
	t.Helper()
	return commentPattern.ReplaceAllString(readFile(t, "index.html"), "")
}

func count(page, pattern string) int {
	return len(regexp.MustCompile(pattern).FindAllString(page, -1))
}

func TestPageStructure(t *testing.T) {
	page := livePage(t)

	checks := []struct {
		name string
		got  int
		want int
	}{
		{"h1", count(page, `<h1[ >]`), 1},
		{"main", count(page, `<main[ >]`), 1},
		{"title", count(page, `<title>[^<]+</title>`), 1},
		{"meta description", count(page, `<meta name="description" content="[^"]{40,}">`), 1},
		{"canonical link", count(page, `<link rel="canonical" href="https://defmsy\.github\.io/alfred-cheat-next/">`), 1},
		{"html lang", count(page, `<html lang="en">`), 1},
		{"viewport", count(page, `<meta name="viewport"`), 1},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s: found %d, want %d", c.name, c.got, c.want)
		}
	}
}

func TestSkipLinkIsTheFirstLink(t *testing.T) {
	page := livePage(t)

	first := regexp.MustCompile(`<a [^>]*href="([^"]*)"`).FindStringSubmatch(page)

	if first == nil || first[1] != "#main" {
		t.Errorf("first link = %v, want the skip link to #main", first)
	}
}

func TestImagesHaveAltTextAndSize(t *testing.T) {
	for _, img := range regexp.MustCompile(`<img [^>]*>`).FindAllString(livePage(t), -1) {
		for _, attr := range []string{"alt=", "width=", "height="} {
			if !strings.Contains(img, attr) {
				t.Errorf("%s is missing %s", img, attr)
			}
		}
	}
}

// The screenshots are the page's heaviest files. The width and height in the
// HTML must match the file's proportions, or the layout jumps while it loads.
func TestScreenshots(t *testing.T) {
	images := regexp.MustCompile(`<img [^>]*>`).FindAllString(livePage(t), -1)
	if len(images) != 3 {
		t.Fatalf("found %d images, want the 3 Alfred screenshots", len(images))
	}
	attr := func(tag, name string) string {
		m := regexp.MustCompile(name + `="([^"]*)"`).FindStringSubmatch(tag)
		if m == nil {
			t.Fatalf("%s has no %s", tag, name)
		}
		return m[1]
	}
	for _, img := range images {
		src := attr(img, "src")
		if alt := attr(img, "alt"); len(alt) < 60 {
			t.Errorf("%s: alt text is %d characters, describe what the screenshot shows", src, len(alt))
		}
		file, err := os.Open(filepath.Join(".", src)) //nolint:gosec // G304: src comes from our own index.html.
		if err != nil {
			t.Fatal(err)
		}
		config, err := png.DecodeConfig(file)
		_ = file.Close()
		if err != nil {
			t.Fatalf("%s is not a PNG: %v", src, err)
		}
		width, _ := strconv.Atoi(attr(img, "width"))
		height, _ := strconv.Atoi(attr(img, "height"))
		if width == 0 || height == 0 || width*config.Height != height*config.Width {
			t.Errorf("%s: width x height %dx%d does not match the file's proportions %dx%d", src, width, height, config.Width, config.Height)
		}
		if width*2 > config.Width {
			t.Errorf("%s: displayed at %d px but the file is only %d px wide, too small for a high-density screen", src, width, config.Width)
		}
		info, err := os.Stat(filepath.Join(".", src))
		if err != nil {
			t.Fatal(err)
		}
		if info.Size() > 400*1024 {
			t.Errorf("%s is %d KB, want at most 400 KB", src, info.Size()/1024)
		}
	}
}

func TestInternalLinksResolve(t *testing.T) {
	page := livePage(t)
	ids := map[string]bool{}
	for _, m := range regexp.MustCompile(`\sid="([^"]+)"`).FindAllStringSubmatch(page, -1) {
		if ids[m[1]] {
			t.Errorf("duplicate id %q", m[1])
		}
		ids[m[1]] = true
	}

	for _, m := range regexp.MustCompile(`href="#([^"]*)"`).FindAllStringSubmatch(page, -1) {
		if !ids[m[1]] {
			t.Errorf("link to #%s has no target", m[1])
		}
	}
}

func TestLocalFilesAreThere(t *testing.T) {
	page := livePage(t)
	for _, m := range regexp.MustCompile(`(?:href|src)="([^"#:]+)"`).FindAllStringSubmatch(page, -1) {
		if _, err := os.Stat(filepath.Join(".", m[1])); err != nil {
			t.Errorf("%s is referenced but missing: %v", m[1], err)
		}
	}
}

// The page must not load anything from another origin, and may link only to
// this project and to the project it replaces.
func TestOnlyExpectedExternalAddresses(t *testing.T) {
	allowed := []string{
		"https://github.com/defmsy/alfred-cheat-next",
		"https://github.com/wayneyaoo/alfred-cheat",
		"https://defmsy.github.io/alfred-cheat-next/",
		"https://www.bestpractices.dev/projects/18076", // a link only: the badge image is not embedded, so the page makes no third-party request
	}
	for _, name := range []string{"index.html", "404.html", "style.css"} {
		content := readFile(t, name)
		if name == "index.html" {
			content = livePage(t)
		}
		for _, address := range regexp.MustCompile(`https?://[^"')\s<]+`).FindAllString(content, -1) {
			if address == "http://www.w3.org/2000/svg" {
				continue // an XML namespace in the inline icon, not a request
			}
			if !hasAnyPrefix(address, allowed) {
				t.Errorf("%s: unexpected address %s", name, address)
			}
		}
	}
}

func hasAnyPrefix(s string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if strings.HasPrefix(s, prefix) {
			return true
		}
	}
	return false
}

func TestNotFoundPageIsNotIndexed(t *testing.T) {
	page := readFile(t, "404.html")

	if !strings.Contains(page, `<meta name="robots" content="noindex">`) {
		t.Error("404.html must say noindex")
	}
	if count(page, `<h1[ >]`) != 1 {
		t.Error("404.html needs exactly one h1")
	}
}

// The install commands on the page must be the ones in the README.
func TestInstallCommandsMatchTheReadme(t *testing.T) {
	readme := readFile(t, filepath.Join("..", "README.md"))
	page := livePage(t)
	for _, command := range []string{
		"shasum -a 256 -c checksums.txt",
		"gh attestation verify alfred-cheat-next-X.Y.Z.alfredworkflow --repo defmsy/alfred-cheat-next",
		"xattr -d com.apple.quarantine alfred-cheat-next-X.Y.Z.alfredworkflow",
	} {
		if !strings.Contains(readme, command) {
			t.Errorf("README does not contain %q", command)
		}
		if !strings.Contains(page, command) {
			t.Errorf("page does not contain %q", command)
		}
	}
}

// contrastPairs are the foreground and background variables that the style
// sheet really combines.
var contrastPairs = [][2]string{
	{"ink", "bg"},
	{"muted", "bg"},
	{"accent", "bg"},
	{"on-accent", "accent"},
	{"ink", "surface"},
	{"muted", "surface"},
	{"accent", "surface"},
}

func TestContrastMeetsWCAGAA(t *testing.T) {
	css := readFile(t, "style.css")
	light, dark, found := strings.Cut(css, "@media (prefers-color-scheme: dark)")
	if !found {
		t.Fatal("style.css has no dark colour scheme")
	}
	for scheme, block := range map[string]string{"light": light, "dark": firstBlock(dark)} {
		colours := parseColours(t, block)
		if scheme == "dark" {
			// The dark block overrides some variables; the others come from light.
			for name, value := range parseColours(t, light) {
				if _, overridden := colours[name]; !overridden {
					colours[name] = value
				}
			}
		}
		for _, pair := range contrastPairs {
			fg, bg := colours[pair[0]], colours[pair[1]]
			if ratio := contrastRatio(t, fg, bg); ratio < 4.5 {
				t.Errorf("%s: %s on %s = %.2f, want at least 4.5", scheme, pair[0], pair[1], ratio)
			}
		}
	}
}

// firstBlock returns the text of the first :root { ... } block in s.
func firstBlock(s string) string {
	start := strings.Index(s, ":root {")
	end := strings.Index(s[start:], "}")
	return s[start : start+end]
}

func parseColours(t *testing.T, block string) map[string]string {
	t.Helper()
	colours := map[string]string{}
	for _, m := range regexp.MustCompile(`--([a-z-]+):\s*(#[0-9a-fA-F]{6})`).FindAllStringSubmatch(block, -1) {
		colours[m[1]] = m[2]
	}
	return colours
}

func contrastRatio(t *testing.T, a, b string) float64 {
	t.Helper()
	la, lb := luminance(t, a), luminance(t, b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// luminance is the relative luminance of a #rrggbb colour, as WCAG defines it.
func luminance(t *testing.T, hex string) float64 {
	t.Helper()
	if len(hex) != 7 {
		t.Fatalf("not a #rrggbb colour: %q", hex)
	}
	var channels [3]float64
	for i := range channels {
		value, err := strconv.ParseUint(hex[1+2*i:3+2*i], 16, 8)
		if err != nil {
			t.Fatal(err)
		}
		c := float64(value) / 255
		if c <= 0.03928 {
			channels[i] = c / 12.92
		} else {
			channels[i] = math.Pow((c+0.055)/1.055, 2.4)
		}
	}
	return 0.2126*channels[0] + 0.7152*channels[1] + 0.0722*channels[2]
}
