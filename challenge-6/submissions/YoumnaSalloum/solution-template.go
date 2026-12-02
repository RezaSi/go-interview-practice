// Package challenge6 contains the solution for Challenge 6.
package challenge6

import (
"strings"
"unicode"
)

// CountWordFrequency takes a string containing multiple words and returns
// a map where each key is a word and the value is the number of times that
// word appears in the string. The comparison is case-insensitive.
//
// Words are defined as sequences of letters and digits.
// All words are converted to lowercase before counting.
// All punctuation, spaces, and other non-alphanumeric characters are ignored.
//
// For example:
// Input: "The quick brown fox jumps over the lazy dog."
// Output: map[string]int{"the": 2, "quick": 1, "brown": 1, "fox": 1, "jumps": 1, "over": 1, "lazy": 1, "dog": 1}
func isSplitter(r rune) bool {
	if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '\'' || r == '’' {
		return false
	}
	return true
}

func CountWordFrequency(text string) map[string]int {
	words := strings.FieldsFunc(text, isSplitter)
	m := make(map[string]int)

	for _, word := range words {
		cleaned := CleanWord(word)
		if cleaned != "" {
			m[cleaned]++
		}
	}
	return m
}

func CleanWord(word string) string {
	lower := strings.ToLower(word)
	var b strings.Builder
	for _, r := range lower {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}