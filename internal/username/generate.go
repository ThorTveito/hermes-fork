// Package username provides utilities for generating usernames from personal names.
// It handles international characters, Norwegian transliteration, and enforces
// length constraints while prioritizing uniqueness.
package username

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

const (
	// MaxUsernameLen defines the maximum length allowed for generated usernames.
	MaxUsernameLen = 7
	// MinLastNameChars specifies the minimum number of characters to include from the last name
	// when constructing usernames. This helps ensure usernames remain distinguishable even when
	// first names are similar.
	MinLastNameChars = 2
)

// Generate creates a username from first and last names following these rules:
//   - The username has a maximum length of 7 characters.
//   - The username contains only alphabetic characters.
//   - The username is lowercase only.
//   - The username prioritizes the first name, but ensures that the last name gets at least 2
//     characters when possible.
//   - The username uses all available characters if the combined cleaned names are shorter than
//     7 characters.
//   - Norwegian characters are transliterated.
func Generate(firstName, lastName string) string {
	if firstName == "" && lastName == "" {
		return ""
	}
	if firstName == "" {
		return sanitizeName(lastName, MaxUsernameLen)
	}
	if lastName == "" {
		return sanitizeName(firstName, MaxUsernameLen)
	}

	sanitizedFirst := sanitizeName(firstName, MaxUsernameLen)
	sanitizedLast := sanitizeName(lastName, MaxUsernameLen)

	return combineNames(sanitizedFirst, sanitizedLast)
}

// combineNames combines first and last names according to the allocation rules.
// It prioritizes the first name while ensuring the last name gets at least
// MinLastNameChars characters when possible. If the combined length exceeds
// MaxUsernameLen, it truncates using the allocation algorithm.
func combineNames(sanitizedFirst, sanitizedLast string) string {
	combinedLen := utf8.RuneCountInString(sanitizedFirst) + utf8.RuneCountInString(sanitizedLast)

	// If combined length is already within limit, use everything
	if combinedLen <= MaxUsernameLen {
		return sanitizedFirst + sanitizedLast
	}

	// Determine how many characters each name should contribute
	allocatedFirstChars, allocatedLastChars := allocateCharacters(utf8.RuneCountInString(sanitizedFirst), utf8.RuneCountInString(sanitizedLast))

	firstPart := runeSlice(sanitizedFirst, allocatedFirstChars)
	lastPart := runeSlice(sanitizedLast, allocatedLastChars)

	return firstPart + lastPart
}

// runeSlice returns the first n runes of a string, properly handling UTF-8 encoding.
// Unlike standard string slicing which operates on bytes, this function ensures
// we don't break multi-byte characters. It returns the entire string if n exceeds
// the string length, and the empty string if n <= 0.
func runeSlice(s string, n int) string {
	if n <= 0 {
		return ""
	}

	count := 0
	for i := range s {
		if count == n {
			return s[:i]
		}
		count++
	}

	return s
}

// allocateCharacters determines how many characters to take from first and last names
// to create a username within MaxUsernameLen while respecting MinLastNameChars.
// The algorithm prioritizes the first name but guarantees the last name gets at
// least MinLastNameChars characters when available.
// It returns (firstChars, lastChars) allocation counts.
func allocateCharacters(firstNameLen, lastNameLen int) (int, int) {
	// Ensure that the last name gets at least MinLastNameChars if possible
	minLastChars := min(lastNameLen, MinLastNameChars)

	// Calculate maximum characters we can take from the first name
	maxFirstChars := MaxUsernameLen - minLastChars

	// Take as much as possible from the first name, respecting the limit
	allocatedFirstChars := min(firstNameLen, maxFirstChars)

	// Use remaining space for the last name
	allocatedLastChars := min(lastNameLen, MaxUsernameLen-allocatedFirstChars)

	return allocatedFirstChars, allocatedLastChars
}

// sanitizeName removes non-alphabetic characters, converts to lowercase, and handles
// special character transliteration. Norwegian characters are transliterated
// to their multi-character equivalents (ae, oe, aa). Other diacritical marks are
// removed. The function respects the maxLen parameter and may truncate results.
func sanitizeName(name string, maxLen int) string {
	var builder strings.Builder
	builder.Grow(len(name) * 2) // Extra space for transliterations

	for _, r := range strings.ToLower(name) {
		// Handle Norwegian character transliteration first, before diacritics removal
		switch r {
		case 'æ':
			if builder.Len()+2 <= maxLen {
				builder.WriteString("ae")
			} else if builder.Len()+1 <= maxLen {
				builder.WriteString("a")
			}
		case 'ø':
			if builder.Len()+2 <= maxLen {
				builder.WriteString("oe")
			} else if builder.Len()+1 <= maxLen {
				builder.WriteString("o")
			}
		case 'å':
			if builder.Len()+2 <= maxLen {
				builder.WriteString("aa")
			} else if builder.Len()+1 <= maxLen {
				builder.WriteString("a")
			}
		default:
			// For other characters, remove diacritics and only allow ASCII letters
			normalized := removeDiacritics(string(r))

			// Process the normalized character(s)
			for _, nr := range normalized {
				if nr >= 'a' && nr <= 'z' {
					if builder.Len()+1 <= maxLen {
						builder.WriteRune(nr)
					}
				}
			}
		}

		if builder.Len() >= maxLen {
			break
		}
	}

	return builder.String()
}

// removeDiacritics removes diacritical marks from characters using Unicode normalization.
// It decomposes characters (NFD), removes combining marks, then recomposes (NFC).
func removeDiacritics(s string) string {
	t := transform.Chain(
		norm.NFD,
		runes.Remove(runes.In(unicode.Mn)), // Remove nonspacing marks
		norm.NFC,
	)

	result, _, _ := transform.String(t, s)

	return result
}
