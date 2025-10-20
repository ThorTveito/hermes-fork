// Package password provides secure password generation utilities.
//
// This package generates cryptographically secure passwords with configurable
// character sets and complexity requirements. It uses [crypto/rand] for secure
// random number generation and avoids ambiguous characters to prevent
// user confusion.
//
// Generated passwords meet [Microsoft Entra ID password policies] by default.
//
// [Microsoft Entra ID password policies]: https://learn.microsoft.com/en-us/entra/identity/authentication/concept-sspr-policy
package password

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"unicode/utf8"
)

// Character sets for password generation based on [Microsoft Entra ID password policies].
// Microsoft Entra ID allows specific characters and excludes Unicode characters.
// Ambiguous characters like 'l', 'I', 'O', '0', '1' are excluded by default
// to prevent user confusion during manual entry.
//
// [Microsoft Entra ID password policies]: https://learn.microsoft.com/en-us/entra/identity/authentication/concept-sspr-policy
const (
	LowerCase = "abcdefghjkmnpqrstuvwxyz"            // lowercase letters excluding ambiguous characters.
	UpperCase = "ABCDEFGHJKMNPQRSTUVWXYZ"            // uppercase letters excluding ambiguous characters.
	Digits    = "23456789"                           // digits excluding ambiguous characters.
	Special   = "@#$%^&*-_!+=[]{}|\\:',.?/`~\"();<>" // safe special characters that work well across systems.
	Ambiguous = "il1Lo0O"                            // ambiguous characters that are often confused.
)

// Default configuration constants based on [Microsoft Entra ID password policies].
//
// [Microsoft Entra ID password policies]: https://learn.microsoft.com/en-us/entra/identity/authentication/concept-sspr-policy
const (
	DefaultLength       = 12  // the default password length.
	DefaultMinUppercase = 1   // the default minimum uppercase letters.
	DefaultMinLowercase = 1   // the default minimum lowercase letters.
	DefaultMinDigits    = 1   // the default minimum digits.
	DefaultMinSpecial   = 1   // the default minimum special characters.
	MinPasswordLength   = 8   // the absolute minimum password length.
	MaxPasswordLength   = 256 // the maximum supported password length.
)

// Options configures password generation parameters.
type Options struct {
	// Length specifies the total password length.
	Length int

	// MinUppercase specifies minimum uppercase letters required.
	MinUppercase int

	// MinLowercase specifies minimum lowercase letters required.
	MinLowercase int

	// MinDigits specifies minimum digits required.
	MinDigits int

	// MinSpecial specifies minimum special characters required.
	MinSpecial int

	// AllowAmbiguous enables ambiguous characters.
	AllowAmbiguous bool

	// ExcludeChars specifies additional characters to exclude.
	ExcludeChars string

	// CustomSpecial allows overriding the default special character set.
	CustomSpecial string
}

// Validate checks if the options are valid and returns an error if not.
func (o Options) Validate() error {
	if o.Length < MinPasswordLength {
		return fmt.Errorf("password length must be at least %d", MinPasswordLength)
	}

	if o.Length > MaxPasswordLength {
		return fmt.Errorf("password length must be at most %d", MaxPasswordLength)
	}

	minRequired := o.MinUppercase + o.MinLowercase + o.MinDigits + o.MinSpecial
	if minRequired > o.Length {
		return fmt.Errorf("minimum requirements (%d) exceed password length (%d)",
			minRequired, o.Length)
	}

	if o.MinUppercase < 0 || o.MinLowercase < 0 || o.MinDigits < 0 || o.MinSpecial < 0 {
		return errors.New("minimum requirements cannot be negative")
	}

	// Microsoft Entra ID requires at least 3 out of 4 character types
	characterTypesRequired := 0
	if o.MinUppercase > 0 {
		characterTypesRequired++
	}
	if o.MinLowercase > 0 {
		characterTypesRequired++
	}
	if o.MinDigits > 0 {
		characterTypesRequired++
	}
	if o.MinSpecial > 0 {
		characterTypesRequired++
	}

	if characterTypesRequired < 3 {
		return errors.New("at least 3 out of 4 character types required " +
			"(uppercase, lowercase, digits, symbols) to meet Microsoft Entra ID requirements")
	}

	return nil
}

// PresetOptions provides common password generation presets.
var PresetOptions = struct {
	// Weak generates weak passwords (not recommended for production).
	Weak Options

	// Medium generates medium strength passwords.
	Medium Options

	// Strong generates strong passwords (recommended default).
	Strong Options

	// VeryStrong generates very strong passwords,
	VeryStrong Options

	// EntraID generates passwords that meet [Microsoft Entra ID password policies].
	//
	// [Microsoft Entra ID password policies]: https://learn.microsoft.com/en-us/entra/identity/authentication/concept-sspr-policy
	EntraID Options
}{
	Weak: Options{
		Length:       8, // Entra ID minimum
		MinUppercase: 1,
		MinLowercase: 1,
		MinDigits:    1,
		MinSpecial:   0, // Only 3 of 4 types required
	},
	Medium: Options{
		Length:       10,
		MinUppercase: 1,
		MinLowercase: 1,
		MinDigits:    1,
		MinSpecial:   1, // All 4 types
	},
	Strong: Options{
		Length:       12,
		MinUppercase: 2,
		MinLowercase: 2,
		MinDigits:    2,
		MinSpecial:   1,
	},
	VeryStrong: Options{
		Length:       16,
		MinUppercase: 3,
		MinLowercase: 3,
		MinDigits:    3,
		MinSpecial:   2,
	},
	EntraID: Options{
		Length:       12,
		MinUppercase: 1,
		MinLowercase: 1,
		MinDigits:    1,
		MinSpecial:   1,
	},
}

// Generate creates a secure password using default options.
// Returns a 12-character password with at least 1 uppercase, 1 lowercase,
// 1 digit, and 1 special character.
func Generate() (string, error) {
	return GenerateWithOptions(DefaultOptions())
}

// DefaultOptions returns the default password generation options.
func DefaultOptions() Options {
	return Options{
		Length:         DefaultLength,
		MinUppercase:   DefaultMinUppercase,
		MinLowercase:   DefaultMinLowercase,
		MinDigits:      DefaultMinDigits,
		MinSpecial:     DefaultMinSpecial,
		AllowAmbiguous: false,
	}
}

// GenerateStrong creates a strong password using the Strong option preset.
// Returns a 12-character password with at least 2 uppercase, 2 lowercase,
// 2 digits, and 1 special character.
func GenerateStrong() (string, error) {
	return GenerateWithOptions(PresetOptions.Strong)
}

// GenerateWithOptions creates a secure password using the provided options.
// The password will contain at least the minimum required characters from
// each category, with the remaining positions filled randomly.
func GenerateWithOptions(opts Options) (string, error) {
	if err := opts.Validate(); err != nil {
		return "", fmt.Errorf("invalid options: %w", err)
	}

	// Build character sets
	charSets := buildCharacterSets(opts)

	// Generate password with required minimums
	password := make([]byte, opts.Length)
	pos := 0

	// Add minimum required characters
	pos = addRequiredChars(password, pos, charSets.uppercase, opts.MinUppercase)
	pos = addRequiredChars(password, pos, charSets.lowercase, opts.MinLowercase)
	pos = addRequiredChars(password, pos, charSets.digits, opts.MinDigits)
	pos = addRequiredChars(password, pos, charSets.special, opts.MinSpecial)

	// Fill remaining positions with random characters from all sets
	allChars := charSets.uppercase + charSets.lowercase + charSets.digits + charSets.special
	for pos < opts.Length {
		char, err := randomChar(allChars)
		if err != nil {
			return "", fmt.Errorf("failed to generate random character: %w", err)
		}

		password[pos] = char
		pos++
	}

	// Shuffle the password to randomize positions
	if err := shuffle(password); err != nil {
		return "", fmt.Errorf("failed to shuffle password: %w", err)
	}

	return string(password), nil
}

// characterSets holds the character sets for password generation.
type characterSets struct {
	uppercase string
	lowercase string
	digits    string
	special   string
}

// buildCharacterSets constructs the character sets based on options.
func buildCharacterSets(opts Options) characterSets {
	sets := characterSets{
		uppercase: UpperCase,
		lowercase: LowerCase,
		digits:    Digits,
		special:   Special,
	}

	// Add ambiguous characters if allowed
	if opts.AllowAmbiguous {
		for _, char := range Ambiguous {
			switch {
			case char >= 'A' && char <= 'Z':
				sets.uppercase += string(char)
			case char >= 'a' && char <= 'z':
				sets.lowercase += string(char)
			case char >= '0' && char <= '9':
				sets.digits += string(char)
			}
		}
	}

	// Use custom special characters if provided
	if opts.CustomSpecial != "" {
		sets.special = opts.CustomSpecial
	}

	// Remove excluded characters
	if opts.ExcludeChars != "" {
		sets.uppercase = removeChars(sets.uppercase, opts.ExcludeChars)
		sets.lowercase = removeChars(sets.lowercase, opts.ExcludeChars)
		sets.digits = removeChars(sets.digits, opts.ExcludeChars)
		sets.special = removeChars(sets.special, opts.ExcludeChars)
	}

	return sets
}

// addRequiredChars adds the required number of characters from a charset to the password.
func addRequiredChars(password []byte, startPos int, charset string, count int) int {
	for i := range count {
		char, err := randomChar(charset)
		if err != nil {
			// This should not happen if validation passed, but handle gracefully
			continue
		}

		password[startPos+i] = char
	}

	return startPos + count
}

// randomChar returns a random character from the given charset.
func randomChar(charset string) (byte, error) {
	if utf8.RuneCountInString(charset) == 0 {
		return 0, errors.New("charset cannot be empty")
	}

	n, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
	if err != nil {
		return 0, err
	}

	return charset[n.Int64()], nil
}

// shuffle randomly shuffles the password bytes using the [Fisher-Yates algorithm].
//
// [Fisher-Yates algorithm]: https://en.wikipedia.org/wiki/Fisher-Yates_shuffle
func shuffle(password []byte) error {
	for i := len(password) - 1; i > 0; i-- {
		j, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			return err
		}

		password[i], password[j.Int64()] = password[j.Int64()], password[i]
	}

	return nil
}

// removeChars removes all occurrences of characters specified in remove from the source string.
func removeChars(from, remove string) string {
	result := from

	for _, r := range remove {
		result = strings.ReplaceAll(result, string(r), "")
	}

	return result
}
