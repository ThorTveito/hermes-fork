package password

import (
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func TestGenerate(t *testing.T) {
	password, err := Generate()
	if err != nil {
		t.Fatalf("Generate() failed: %v", err)
	}

	if utf8.RuneCountInString(password) != DefaultLength {
		t.Errorf("Expected password length %d, got %d", DefaultLength, utf8.RuneCountInString(password))
	}

	validatePasswordComplexity(t, password, DefaultOptions())
}

func TestGenerateStrong(t *testing.T) {
	password, err := GenerateStrong()
	if err != nil {
		t.Fatalf("GenerateStrong() failed: %v", err)
	}

	if utf8.RuneCountInString(password) != PresetOptions.Strong.Length {
		t.Errorf("Expected password length %d, got %d",
			PresetOptions.Strong.Length, utf8.RuneCountInString(password))
	}

	validatePasswordComplexity(t, password, PresetOptions.Strong)
}

func TestGenerateWithOptions(t *testing.T) {
	tests := []struct {
		name string
		opts Options
	}{
		{
			name: "Default options",
			opts: DefaultOptions(),
		},
		{
			name: "Minimum length (Microsoft Entra ID minimum)",
			opts: Options{
				Length:       8,
				MinUppercase: 1,
				MinLowercase: 1,
				MinDigits:    1,
				MinSpecial:   0, // 3 out of 4 types required
			},
		},
		{
			name: "Long password",
			opts: Options{
				Length:       20,
				MinUppercase: 3,
				MinLowercase: 3,
				MinDigits:    3,
				MinSpecial:   2,
			},
		},
		{
			name: "No special characters",
			opts: Options{
				Length:       12,
				MinUppercase: 4,
				MinLowercase: 4,
				MinDigits:    4,
				MinSpecial:   0,
			},
		},
		{
			name: "With ambiguous characters",
			opts: Options{
				Length:         12,
				MinUppercase:   2,
				MinLowercase:   2,
				MinDigits:      2,
				MinSpecial:     1,
				AllowAmbiguous: true,
			},
		},
		{
			name: "Custom special characters",
			opts: Options{
				Length:        12,
				MinUppercase:  2,
				MinLowercase:  2,
				MinDigits:     2,
				MinSpecial:    1,
				CustomSpecial: "!@#",
			},
		},
		{
			name: "Exclude characters",
			opts: Options{
				Length:       12,
				MinUppercase: 2,
				MinLowercase: 2,
				MinDigits:    2,
				MinSpecial:   1,
				ExcludeChars: "aeiou",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			password, err := GenerateWithOptions(tt.opts)
			if err != nil {
				t.Fatalf("GenerateWithOptions() failed: %v", err)
			}

			if utf8.RuneCountInString(password) != tt.opts.Length {
				t.Errorf("Expected password length %d, got %d",
					tt.opts.Length, utf8.RuneCountInString(password))
			}

			validatePasswordComplexity(t, password, tt.opts)

			// Test excluded characters
			if tt.opts.ExcludeChars != "" {
				for _, char := range tt.opts.ExcludeChars {
					if strings.ContainsRune(password, char) {
						t.Errorf("Password contains excluded character: %c", char)
					}
				}
			}

			// Test custom special characters
			if tt.opts.CustomSpecial != "" && tt.opts.MinSpecial > 0 {
				hasCustomSpecial := false
				for _, char := range password {
					if strings.ContainsRune(tt.opts.CustomSpecial, char) {
						hasCustomSpecial = true
						break
					}
				}
				if !hasCustomSpecial {
					t.Errorf("Password should contain at least one custom special character from: %s",
						tt.opts.CustomSpecial)
				}
			}
		})
	}
}

func TestOptions_Validate(t *testing.T) {
	tests := []struct {
		name    string
		opts    Options
		wantErr bool
	}{
		{
			name: "Valid options",
			opts: DefaultOptions(),
		},
		{
			name: "Password too short (below Entra ID minimum)",
			opts: Options{
				Length:       7,
				MinUppercase: 1,
				MinLowercase: 1,
				MinDigits:    1,
				MinSpecial:   0,
			},
			wantErr: true,
		},
		{
			name: "Password too long (above Entra ID maximum)",
			opts: Options{
				Length:       300,
				MinUppercase: 1,
				MinLowercase: 1,
				MinDigits:    1,
				MinSpecial:   1,
			},
			wantErr: true,
		},
		{
			name: "Requirements exceed length",
			opts: Options{
				Length:       8,
				MinUppercase: 3,
				MinLowercase: 3,
				MinDigits:    3,
				MinSpecial:   3,
			},
			wantErr: true,
		},
		{
			name: "Negative requirements",
			opts: Options{
				Length:       12,
				MinUppercase: -1,
				MinLowercase: 2,
				MinDigits:    2,
				MinSpecial:   1,
			},
			wantErr: true,
		},
		{
			name: "Insufficient character types",
			opts: Options{
				Length:       12,
				MinUppercase: 0,
				MinLowercase: 1,
				MinDigits:    1,
				MinSpecial:   0,
			},
			wantErr: true,
		},
		{
			name: "Zero requirements but valid (3 types)",
			opts: Options{
				Length:       12,
				MinUppercase: 1,
				MinLowercase: 1,
				MinDigits:    1,
				MinSpecial:   0,
			},
		},
		{
			name: "Exactly 3 character types (minimum valid)",
			opts: Options{
				Length:       10,
				MinUppercase: 2,
				MinLowercase: 2,
				MinDigits:    2,
				MinSpecial:   0,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.opts.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Options.Validate() error = %v", err)
			}
		})
	}
}

func TestPresetOptions(t *testing.T) {
	presets := map[string]Options{
		"Weak":       PresetOptions.Weak,
		"Medium":     PresetOptions.Medium,
		"Strong":     PresetOptions.Strong,
		"VeryStrong": PresetOptions.VeryStrong,
		"EntraID":    PresetOptions.EntraID,
	}

	for name, opts := range presets {
		t.Run(name, func(t *testing.T) {
			if err := opts.Validate(); err != nil {
				t.Errorf("Preset %s has invalid options: %v", name, err)
			}

			password, err := GenerateWithOptions(opts)
			if err != nil {
				t.Fatalf("Failed to generate password with %s preset: %v", name, err)
			}

			validatePasswordComplexity(t, password, opts)

			// Test that weak preset meets minimum requirements
			if name == "Weak" && opts.Length != MinPasswordLength {
				t.Errorf("Weak preset should use minimum length %d, got %d",
					MinPasswordLength, opts.Length)
			}
		})
	}
}

func TestDefaultOptions(t *testing.T) {
	opts := DefaultOptions()

	expected := Options{
		Length:         DefaultLength,
		MinUppercase:   DefaultMinUppercase,
		MinLowercase:   DefaultMinLowercase,
		MinDigits:      DefaultMinDigits,
		MinSpecial:     DefaultMinSpecial,
		AllowAmbiguous: false,
	}

	if opts != expected {
		t.Errorf("DefaultOptions() = %+v, want %+v", opts, expected)
	}

	if err := opts.Validate(); err != nil {
		t.Errorf("DefaultOptions() should be valid: %v", err)
	}
}

func TestRandomChar(t *testing.T) {
	charset := "abcdef"

	// Test that randomChar returns valid characters
	for range 100 {
		char, err := randomChar(charset)
		if err != nil {
			t.Fatalf("randomChar() failed: %v", err)
		}

		if !strings.ContainsRune(charset, rune(char)) {
			t.Errorf("randomChar() returned invalid character: %c", char)
		}
	}
}

func TestRandomChar_EmptyCharset(t *testing.T) {
	_, err := randomChar("")
	if err == nil {
		t.Error("randomChar() should fail with empty charset")
	}

	expectedError := "charset cannot be empty"
	if !strings.Contains(err.Error(), expectedError) {
		t.Errorf("Expected error containing %q, got %q", expectedError, err.Error())
	}
}

func TestShuffle(t *testing.T) {
	original := []byte("abcdefghijklmnop")
	password := make([]byte, len(original))

	copy(password, original)

	err := shuffle(password)
	if err != nil {
		t.Fatalf("shuffle() failed: %v", err)
	}

	// Check that all characters are still present
	if len(password) != len(original) {
		t.Errorf("shuffle() changed password length")
	}

	// Check that we have the same characters
	originalStr := string(original)
	shuffledStr := string(password)

	for _, char := range originalStr {
		if strings.Count(originalStr, string(char)) != strings.Count(shuffledStr, string(char)) {
			t.Errorf("shuffle() changed character frequencies")
		}
	}
}

func TestRemoveChars(t *testing.T) {
	tests := []struct {
		name     string
		from     string
		remove   string
		expected string
	}{
		{
			name:     "Remove vowels",
			from:     "abcdefghijklmnopqrstuvwxyz",
			remove:   "aeiou",
			expected: "bcdfghjklmnpqrstvwxyz",
		},
		{
			name:     "Remove nothing",
			from:     "abcdef",
			remove:   "xyz",
			expected: "abcdef",
		},
		{
			name:     "Remove all",
			from:     "abc",
			remove:   "abc",
			expected: "",
		},
		{
			name:     "Empty from",
			from:     "",
			remove:   "abc",
			expected: "",
		},
		{
			name:     "Empty remove",
			from:     "abcdef",
			remove:   "",
			expected: "abcdef",
		},
		{
			name:     "Remove duplicates",
			from:     "aabbccdd",
			remove:   "ac",
			expected: "bbdd",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := removeChars(tt.from, tt.remove)

			if result != tt.expected {
				t.Errorf("removeChars(%q, %q) = %q, want %q", tt.from, tt.remove, result, tt.expected)
			}
		})
	}
}

func TestPasswordUniqueness(t *testing.T) {
	// Generate multiple passwords and ensure they're different
	passwords := make(map[string]bool)

	for range 100 {
		password, err := Generate()
		if err != nil {
			t.Fatalf("Generate() failed: %v", err)
		}

		if passwords[password] {
			t.Errorf("Generated duplicate password: %s", password)
		}

		passwords[password] = true
	}
}

func TestPasswordComplexityDistribution(t *testing.T) {
	// Test that password generation creates good distribution of characters
	opts := Options{
		Length:       100,
		MinUppercase: 20,
		MinLowercase: 20,
		MinDigits:    20,
		MinSpecial:   5,
	}

	password, err := GenerateWithOptions(opts)
	if err != nil {
		t.Fatalf("GenerateWithOptions() failed: %v", err)
	}

	// Count character types
	var uppercase, lowercase, digits, special int

	for _, char := range password {
		switch {
		case strings.ContainsRune(UpperCase, char) || (char == 'I' || char == 'O'): // Include ambiguous if present
			uppercase++
		case strings.ContainsRune(LowerCase, char) || char == 'l':
			lowercase++
		case strings.ContainsRune(Digits, char) || char == '0' || char == '1':
			digits++
		case strings.ContainsRune(Special, char):
			special++
		}
	}

	// Check that we have at least the minimum requirements
	if uppercase < opts.MinUppercase {
		t.Errorf("Expected at least %d uppercase characters, got %d", opts.MinUppercase, uppercase)
	}
	if lowercase < opts.MinLowercase {
		t.Errorf("Expected at least %d lowercase characters, got %d", opts.MinLowercase, lowercase)
	}
	if digits < opts.MinDigits {
		t.Errorf("Expected at least %d digits, got %d", opts.MinDigits, digits)
	}
	if special < opts.MinSpecial {
		t.Errorf("Expected at least %d special characters, got %d", opts.MinSpecial, special)
	}
}

func TestAmbiguousCharacters(t *testing.T) {
	// Test without ambiguous characters
	opts := Options{
		Length:         20,
		MinUppercase:   5,
		MinLowercase:   5,
		MinDigits:      5,
		MinSpecial:     2,
		AllowAmbiguous: false,
	}

	password, err := GenerateWithOptions(opts)
	if err != nil {
		t.Fatalf("GenerateWithOptions() failed: %v", err)
	}

	// Check that no ambiguous characters are present
	for _, char := range password {
		if strings.ContainsRune(Ambiguous, char) {
			t.Errorf("Password contains ambiguous character: %c", char)
		}
	}

	// Test with ambiguous characters allowed
	opts.AllowAmbiguous = true
	password, err = GenerateWithOptions(opts)
	if err != nil {
		t.Fatalf("GenerateWithOptions() with ambiguous failed: %v", err)
	}

	// Just verify it doesn't error and creates valid length
	if utf8.RuneCountInString(password) != opts.Length {
		t.Errorf("Expected password length %d, got %d",
			opts.Length, utf8.RuneCountInString(password))
	}
}

func TestEntraIDCompliance(t *testing.T) {
	// Test that default generation meets Entra ID requirements
	opts := DefaultOptions()

	// Entra ID requirements check
	if opts.Length < MinPasswordLength {
		t.Errorf("Default options don't meet minimum length requirement")
	}

	if opts.Length > MaxPasswordLength {
		t.Errorf("Default options exceed maximum length")
	}

	// Check 3-of-4 character types
	types := 0
	if opts.MinUppercase > 0 {
		types++
	}
	if opts.MinLowercase > 0 {
		types++
	}
	if opts.MinDigits > 0 {
		types++
	}
	if opts.MinSpecial > 0 {
		types++
	}

	if types < 3 {
		t.Errorf("Default options don't meet 3-of-4 character types requirement")
	}
}

// validatePasswordComplexity is a helper function to validate password complexity.
func validatePasswordComplexity(t *testing.T, password string, opts Options) {
	t.Helper()

	var uppercase, lowercase, digits, special int

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			uppercase++
		case unicode.IsLower(char):
			lowercase++
		case unicode.IsDigit(char):
			digits++
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			special++
		}
	}

	if uppercase < opts.MinUppercase {
		t.Errorf("Expected at least %d uppercase characters, got %d", opts.MinUppercase, uppercase)
	}
	if lowercase < opts.MinLowercase {
		t.Errorf("Expected at least %d lowercase characters, got %d", opts.MinLowercase, lowercase)
	}
	if digits < opts.MinDigits {
		t.Errorf("Expected at least %d digits, got %d", opts.MinDigits, digits)
	}
	if special < opts.MinSpecial {
		t.Errorf("Expected at least %d special characters, got %d", opts.MinSpecial, special)
	}

	// Check for ambiguous characters if not allowed
	if !opts.AllowAmbiguous {
		for _, char := range Ambiguous {
			if strings.ContainsRune(password, char) {
				t.Errorf("Password contains ambiguous character: %c", char)
			}
		}
	}
}

func BenchmarkGenerate(b *testing.B) {
	for b.Loop() {
		_, err := Generate()
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGenerateWithOptions(b *testing.B) {
	opts := Options{
		Length:       16,
		MinUppercase: 3,
		MinLowercase: 3,
		MinDigits:    3,
		MinSpecial:   2,
	}

	for b.Loop() {
		_, err := GenerateWithOptions(opts)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGenerateStrong(b *testing.B) {
	for b.Loop() {
		_, err := GenerateStrong()
		if err != nil {
			b.Fatal(err)
		}
	}
}
