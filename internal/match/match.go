// Package match ranks texts against a typed search phrase.
//
// A phrase is split into words at white space, and every word must match the
// text. Matching ignores case and accents. For each word the best of these
// rules counts:
//
//	prefix       the text starts with the word
//	whole word   the word equals a word of the text
//	word prefix  a word of the text starts with it
//	initials     the first letters of the text's words start with it
//	substring    the word occurs anywhere in the text
//	scattered    the word's letters occur in order, with gaps (optional)
//
// The scores of the words add up, and texts rank by total score. See
// docs/design/matcher.md.
package match

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Scores of the rules, best first. Only their order and the gaps between them
// matter.
const (
	scorePrefix     = 100
	scoreWholeWord  = 90
	scoreWordPrefix = 80
	scoreInitials   = 70
	scoreSubstring  = 60
	scoreScattered  = 30
)

// Query is a search phrase prepared for matching.
type Query struct {
	words []string
}

// NewQuery prepares text, a phrase typed by the user.
func NewQuery(text string) Query {
	return Query{words: strings.Fields(fold(text))}
}

// IsEmpty reports whether the phrase has no word, so that it matches anything.
func (q Query) IsEmpty() bool {
	return len(q.words) == 0
}

// Score reports how well text matches q. It is false if any word does not
// match. When scattered is true, a word may also match as letters that occur
// in order with gaps.
func (q Query) Score(text string, scattered bool) (int, bool) {
	return q.scoreFolded(newHaystack(text), scattered)
}

func (q Query) scoreFolded(h haystack, scattered bool) (int, bool) {
	total := 0
	for _, word := range q.words {
		score := h.scoreWord(word, scattered)
		if score == 0 {
			return 0, false
		}
		total += score
	}
	return total, true
}

// Rank returns the items whose text matches q, best first. Items with equal
// scores keep the shorter text first, then their original order. An empty query
// returns all items in their original order.
func Rank[T any](q Query, items []T, text func(T) string, scattered bool) []T {
	if q.IsEmpty() {
		return append([]T(nil), items...)
	}
	type ranked struct {
		item   T
		score  int
		length int
	}
	var matches []ranked
	for _, item := range items {
		h := newHaystack(text(item))
		if score, ok := q.scoreFolded(h, scattered); ok {
			matches = append(matches, ranked{item, score, utf8.RuneCountInString(h.text)})
		}
	}
	sort.SliceStable(matches, func(i, j int) bool {
		if matches[i].score != matches[j].score {
			return matches[i].score > matches[j].score
		}
		return matches[i].length < matches[j].length
	})
	result := make([]T, len(matches))
	for i, m := range matches {
		result[i] = m.item
	}
	return result
}

// haystack is a text prepared for matching.
type haystack struct {
	text     string   // folded text
	words    []string // runs of letters and digits in text
	initials string   // first letter of each word
}

func newHaystack(text string) haystack {
	folded := fold(text)
	words := strings.FieldsFunc(folded, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	var initials strings.Builder
	for _, word := range words {
		r, _ := utf8.DecodeRuneInString(word)
		initials.WriteRune(r)
	}
	return haystack{text: folded, words: words, initials: initials.String()}
}

// scoreWord returns the score of the best rule that word matches, or 0.
func (h haystack) scoreWord(word string, scattered bool) int {
	switch {
	case strings.HasPrefix(h.text, word):
		return scorePrefix
	case h.hasWord(word):
		return scoreWholeWord
	case h.hasWordWithPrefix(word):
		return scoreWordPrefix
	case strings.HasPrefix(h.initials, word):
		return scoreInitials
	case strings.Contains(h.text, word):
		return scoreSubstring
	case scattered && isSubsequence(word, h.text):
		return scoreScattered
	}
	return 0
}

func (h haystack) hasWord(word string) bool {
	for _, w := range h.words {
		if w == word {
			return true
		}
	}
	return false
}

func (h haystack) hasWordWithPrefix(prefix string) bool {
	for _, w := range h.words {
		if strings.HasPrefix(w, prefix) {
			return true
		}
	}
	return false
}

// isSubsequence reports whether the runes of needle occur in order in text.
func isSubsequence(needle, text string) bool {
	rest := needle
	for _, r := range text {
		if rest == "" {
			break
		}
		next, size := utf8.DecodeRuneInString(rest)
		if r == next {
			rest = rest[size:]
		}
	}
	return rest == ""
}

// fold lower-cases s and removes accents, so that "École" becomes "ecole".
func fold(s string) string {
	var folded strings.Builder
	for _, r := range norm.NFD.String(s) {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		folded.WriteRune(unicode.ToLower(r))
	}
	return folded.String()
}
