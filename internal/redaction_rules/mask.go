package redaction_rules

import (
	"math/rand/v2"
	"strings"
	"unicode"
)

// minSharedWordLength is the shortest shared word kept as fixed text. Anything
// shorter could collide with regex syntax (the "d" in \d) when it is restored.
const minSharedWordLength = 3

// maskExamples replaces every letter and digit with a random one, so the
// generator model sees the format of the examples but none of their values.
// Punctuation, spacing, letter case and lengths are kept.
//
// A word found in every example, like the EMP in EMP-1234, gets the same
// stand-in each time so the model can treat it as fixed text. restore puts the
// real words back into the generated pattern.
func maskExamples(examples []string) (masked []string, restore *strings.Replacer) {
	standIns := make(map[string]string)
	used := make(map[string]bool)
	var pairs []string
	for _, word := range sharedWords(examples) {
		standIn := randomize(word)
		for used[standIn] {
			standIn = randomize(word)
		}
		used[standIn] = true
		standIns[word] = standIn
		pairs = append(pairs, standIn, word)
	}

	for _, ex := range examples {
		var b strings.Builder
		for _, run := range splitRuns(ex) {
			if standIn, ok := standIns[run]; ok {
				b.WriteString(standIn)
			} else {
				b.WriteString(randomize(run))
			}
		}
		masked = append(masked, b.String())
	}
	return masked, strings.NewReplacer(pairs...)
}

// sharedWords returns the ASCII words that appear in every example.
func sharedWords(examples []string) []string {
	counts := make(map[string]int)
	var words []string
	for _, ex := range examples {
		seen := make(map[string]bool)
		for _, run := range splitRuns(ex) {
			if len(run) < minSharedWordLength || !isASCIILetter(rune(run[0])) || seen[run] {
				continue
			}
			seen[run] = true
			counts[run]++
			if counts[run] == len(examples) {
				words = append(words, run)
			}
		}
	}
	return words
}

// splitRuns cuts s into runs of ASCII letters and runs of everything else.
func splitRuns(s string) []string {
	var runs []string
	start := 0
	prev := false
	for i, r := range s {
		letter := isASCIILetter(r)
		if i > start && letter != prev {
			runs = append(runs, s[start:i])
			start = i
		}
		prev = letter
	}
	if start < len(s) {
		runs = append(runs, s[start:])
	}
	return runs
}

func isASCIILetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

// randomize swaps each letter and digit for a random one of the same kind.
// The replacement never depends on the original value.
func randomize(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z':
			return 'a' + rand.N[rune](26)
		case r >= 'A' && r <= 'Z':
			return 'A' + rand.N[rune](26)
		case unicode.IsNumber(r):
			return '0' + rand.N[rune](10)
		case unicode.IsLetter(r), unicode.IsMark(r):
			return 'é' // shows only that the text goes beyond a-z
		default:
			return r
		}
	}, s)
}
