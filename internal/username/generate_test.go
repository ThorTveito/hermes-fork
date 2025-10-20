package username

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestGenerate(t *testing.T) {
	tests := []struct {
		name      string
		firstName string
		lastName  string
		expected  string
	}{
		// Basic name combinations
		{
			name:      "Standard full name",
			firstName: "Ola",
			lastName:  "Nordmann",
			expected:  "olanord",
		},
		{
			name:      "Short full name",
			firstName: "Jo",
			lastName:  "Li",
			expected:  "joli",
		},
		{
			name:      "Longer standard full name",
			firstName: "Ola Peder",
			lastName:  "Nordmann",
			expected:  "olapeno",
		},
		{
			name:      "Long compound last name",
			firstName: "Halvor",
			lastName:  "Nordmannseter",
			expected:  "halvono",
		},
		// Hyphenated names
		{
			name:      "Hyphenated first name",
			firstName: "Anne-Lise",
			lastName:  "Nordahl",
			expected:  "annelno",
		},
		{
			name:      "Hyphenated last name",
			firstName: "Lars",
			lastName:  "Berg-Eriksen",
			expected:  "larsber",
		},
		{
			name:      "Double hyphenated full name",
			firstName: "Eva-Marie",
			lastName:  "Haugen-Smith",
			expected:  "evamaha",
		},
		// Names with prefixes and special formatting
		{
			name:      "Last name with nobility prefix",
			firstName: "Marie",
			lastName:  "de la Gardie",
			expected:  "mariede",
		},
		{
			name:      "Last name with multiple spaces",
			firstName: "Carl Johan",
			lastName:  "von der Lippe",
			expected:  "carljvo",
		},
		{
			name:      "Mixed Norwegian and international full name",
			firstName: "Ingrid-Marie",
			lastName:  "O'Sullivan",
			expected:  "ingrios",
		},
		// Edge cases with empty names
		{
			name:      "Empty first name",
			firstName: "",
			lastName:  "Johansen",
			expected:  "johanse",
		},
		{
			name:      "Empty last name",
			firstName: "Mikael",
			lastName:  "",
			expected:  "mikael",
		},
		{
			name:      "Empty full name",
			firstName: "",
			lastName:  "",
			expected:  "",
		},
		// Norwegian character transliteration tests
		{
			name:      "Norwegian full name with 'æ'",
			firstName: "Pær",
			lastName:  "Hansen",
			expected:  "paerhan",
		},
		{
			name:      "Norwegian full name with 'ø'",
			firstName: "Bjørn",
			lastName:  "Sørensen",
			expected:  "bjoerso",
		},
		{
			name:      "Norwegian full name with 'å'",
			firstName: "Åse",
			lastName:  "Åsmund",
			expected:  "aaseaas",
		},
		{
			name:      "Norwegian full name with 'ø' and 'å'",
			firstName: "Åsmund",
			lastName:  "Røed-Øverby",
			expected:  "aasmuro",
		},
		{
			name:      "Norwegian full name with 'æ', 'ø' and 'å'",
			firstName: "Øystein",
			lastName:  "Åse-Pær",
			expected:  "oeystaa",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Generate(tt.firstName, tt.lastName)

			// Verify exact match
			if result != tt.expected {
				t.Errorf("Generate(%q, %q) = %q, want %q",
					tt.firstName, tt.lastName, result, tt.expected)
			}

			// Verify length constraint
			if len(result) > MaxUsernameLen {
				t.Errorf("Generate(%q, %q) = %q (length %d), exceeds max length %d",
					tt.firstName, tt.lastName, result, len(result), MaxUsernameLen)
			}

			// Verify only ASCII alphabetic characters
			for _, r := range result {
				if r < 'a' || r > 'z' {
					t.Errorf("Generate(%q, %q) = %q, contains non-ASCII lowercase letter: %c",
						tt.firstName, tt.lastName, result, r)
				}
			}

			// Verify lowercase
			if result != strings.ToLower(result) {
				t.Errorf("Generate(%q, %q) = %q, not all lowercase",
					tt.firstName, tt.lastName, result)
			}

			// Verify UTF-8 character count
			if utf8.RuneCountInString(result) > MaxUsernameLen {
				t.Errorf("Generate(%q, %q) = %q, rune count %d exceeds max %d",
					tt.firstName, tt.lastName, result, utf8.RuneCountInString(result), MaxUsernameLen)
			}
		})
	}
}

func TestSanitizeName(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		maxLen   int
		expected string
	}{
		// Basic ASCII names
		{
			name:     "Basic international name",
			input:    "John",
			maxLen:   10,
			expected: "john",
		},
		{
			name:     "Basic international name with numbers",
			input:    "John123",
			maxLen:   10,
			expected: "john",
		},
		{
			name:     "Basic name with special characters",
			input:    "Mary-Jane!@#",
			maxLen:   10,
			expected: "maryjane",
		},
		// Norwegian character transliteration
		{
			name:     "Norwegian 'æ' transliteration",
			input:    "Pær",
			maxLen:   10,
			expected: "paer",
		},
		{
			name:     "Norwegian 'ø' transliteration",
			input:    "Bjørn",
			maxLen:   10,
			expected: "bjoern",
		},
		{
			name:     "Norwegian 'å' transliteration",
			input:    "Åse",
			maxLen:   10,
			expected: "aase",
		},
		{
			name:     "Norwegian 'æ', 'ø' and 'å' transliteration",
			input:    "Åsmund-Pær-Øystein",
			maxLen:   20,
			expected: "aasmundpaeroeystein",
		},
		{
			name:     "Norwegian compound name",
			input:    "Kari-Anne",
			maxLen:   10,
			expected: "karianne",
		},
		// International names with diacritics
		{
			name:     "Spanish name with accents",
			input:    "José-María",
			maxLen:   10,
			expected: "josemaria",
		},
		{
			name:     "Portuguese name with diacritics",
			input:    "João-António",
			maxLen:   12,
			expected: "joaoantonio",
		},
		{
			name:     "French name with accents",
			input:    "François-André",
			maxLen:   13,
			expected: "francoisandre",
		},
		{
			name:     "Mixed Norwegian and Spanish",
			input:    "Åse-María",
			maxLen:   10,
			expected: "aasemaria",
		},
		{
			name:     "Complex international mix",
			input:    "André-José-Øystein",
			maxLen:   15,
			expected: "andrejoseoeyste",
		},
		// Names with spaces and prefixes
		{
			name:     "Names with spaces",
			input:    "van der Berg",
			maxLen:   10,
			expected: "vanderberg",
		},
		// Length constraint tests
		{
			name:     "Length limit with Norwegian 'ø' and 'å' vowels",
			input:    "Åsbjørn",
			maxLen:   5,
			expected: "aasbj",
		},
		{
			name:     "Norwegian 'å' character at limit",
			input:    "Åse",
			maxLen:   3,
			expected: "aas",
		},
		{
			name:     "Length limit respected",
			input:    "Verylongname",
			maxLen:   5,
			expected: "veryl",
		},
		{
			name:     "Norwegian name with 'ø' at character limit",
			input:    "Bjørn",
			maxLen:   6,
			expected: "bjoern",
		},
		{
			name:     "Norwegian name with 'ø' exceeds character limit",
			input:    "Bjørn",
			maxLen:   4,
			expected: "bjoe",
		},
		// Edge cases
		{
			name:     "Empty string",
			input:    "",
			maxLen:   10,
			expected: "",
		},
		{
			name:     "Special characters only",
			input:    "123!@#",
			maxLen:   10,
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sanitizeName(tt.input, tt.maxLen)
			if result != tt.expected {
				t.Errorf("sanitizeName(%q, %d) = %q, want %q",
					tt.input, tt.maxLen, result, tt.expected)
			}
		})
	}
}

func TestAllocateCharacters(t *testing.T) {
	tests := []struct {
		name          string
		firstNameLen  int
		lastNameLen   int
		expectedFirst int
		expectedLast  int
	}{
		{
			name:          "Both names fit within limit",
			firstNameLen:  3,
			lastNameLen:   3,
			expectedFirst: 3,
			expectedLast:  3,
		},
		{
			name:          "First name gets priority when both are long",
			firstNameLen:  6,
			lastNameLen:   4,
			expectedFirst: 5,
			expectedLast:  2,
		},
		{
			name:          "Last name shorter than minimum requirement",
			firstNameLen:  8,
			lastNameLen:   1,
			expectedFirst: 6,
			expectedLast:  1,
		},
		{
			name:          "Last name meets minimum requirement exactly",
			firstNameLen:  10,
			lastNameLen:   2,
			expectedFirst: 5,
			expectedLast:  2,
		},
		{
			name:          "Both names very long - respects minimum last",
			firstNameLen:  12,
			lastNameLen:   8,
			expectedFirst: 5,
			expectedLast:  2,
		},
		{
			name:          "Short first name, long last name",
			firstNameLen:  2,
			lastNameLen:   10,
			expectedFirst: 2,
			expectedLast:  5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			first, last := allocateCharacters(tt.firstNameLen, tt.lastNameLen)
			if first != tt.expectedFirst || last != tt.expectedLast {
				t.Errorf("allocateCharacters(%d, %d) = (%d, %d), want (%d, %d)",
					tt.firstNameLen, tt.lastNameLen, first, last, tt.expectedFirst, tt.expectedLast)
			}
		})
	}
}
