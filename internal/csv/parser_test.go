package csv

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

// createTestCSV creates a temporary CSV file for testing.
func createTestCSV(t *testing.T, content string) string {
	tmpDir := t.TempDir()
	csvFile := filepath.Join(tmpDir, "test.csv")

	err := os.WriteFile(csvFile, []byte(content), 0644)
	if err != nil {
		t.Fatalf("Failed to create test CSV file: %v", err)
	}

	return csvFile
}

// validateApplicant performs comprehensive validation of an Applicant struct.
func validateApplicant(t *testing.T, applicant Applicant, expectedName string) {
	t.Helper()

	if applicant.Name != expectedName {
		t.Errorf("Expected name '%s', got '%s'", expectedName, applicant.Name)
	}
	if applicant.FirstName == "" {
		t.Error("FirstName should not be empty")
	}
	if applicant.LastName == "" {
		t.Error("LastName should not be empty")
	}
	if utf8.RuneCountInString(applicant.Username) != 7 {
		t.Errorf("Expected username length 7 characters, got %d: '%s'",
			utf8.RuneCount([]byte(applicant.Username)), applicant.Username)
	}
	if !strings.HasPrefix(applicant.PhoneNumber, "+47") {
		t.Errorf("PhoneNumber should start with +47, got: %s", applicant.PhoneNumber)
	}
	if utf8.RuneCountInString(applicant.PhoneNumber) != 11 { // +47 + 8 digits
		t.Errorf("PhoneNumber should be 11 characters long, got %d: %s", len(applicant.PhoneNumber), applicant.PhoneNumber)
	}
	if applicant.Email == "" {
		t.Error("Email should not be empty")
	}
	if !strings.Contains(applicant.Email, "@") {
		t.Errorf("Email should contain @, got: %s", applicant.Email)
	}
	if applicant.Position == "" {
		t.Error("Position should not be empty")
	}
}

func TestParseNameComponents(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		expectedFirst string
		expectedLast  string
		shouldFail    bool
	}{
		{
			name:          "Standard first and last name",
			input:         "Ola Nordmann",
			expectedFirst: "Ola",
			expectedLast:  "Nordmann",
			shouldFail:    false,
		},
		{
			name:          "Name with one middle name",
			input:         "Ola Peder Nordmann",
			expectedFirst: "Ola",
			expectedLast:  "Peder Nordmann",
			shouldFail:    false,
		},
		{
			name:          "Name with multiple middle names",
			input:         "Kari Anne Solberg Hansen",
			expectedFirst: "Kari",
			expectedLast:  "Anne Solberg Hansen",
			shouldFail:    false,
		},
		{
			name:          "Hyphenated last name",
			input:         "Lars Berg-Eriksen",
			expectedFirst: "Lars",
			expectedLast:  "Berg-Eriksen",
			shouldFail:    false,
		},
		{
			name:          "Name with nobility prefix",
			input:         "Anna von Bergen",
			expectedFirst: "Anna",
			expectedLast:  "von Bergen",
			shouldFail:    false,
		},
		{
			name:       "Only first name",
			input:      "Ola",
			shouldFail: true,
		},
		{
			name:       "Empty string",
			input:      "",
			shouldFail: true,
		},
		{
			name:       "Whitespace only",
			input:      "   ",
			shouldFail: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			firstName, lastName, err := parseNameComponents(tt.input)

			if tt.shouldFail {
				if err == nil {
					t.Errorf("Expected error for input '%s', but got none", tt.input)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error for input '%s': %v", tt.input, err)
				}
				if firstName != tt.expectedFirst {
					t.Errorf("Expected first name '%s', got '%s'", tt.expectedFirst, firstName)
				}
				if lastName != tt.expectedLast {
					t.Errorf("Expected last name '%s', got '%s'", tt.expectedLast, lastName)
				}
			}
		})
	}
}

func TestFormatPhoneNumber(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		expected   string
		shouldFail bool
	}{
		// Valid formats
		{
			name:       "Standard 8-digit number",
			input:      "48458704",
			expected:   "+4748458704",
			shouldFail: false,
		},
		{
			name:       "Number with spaces in common format",
			input:      "484 58 704",
			expected:   "+4748458704",
			shouldFail: false,
		},
		{
			name:       "Number with spaces in alternative format",
			input:      "484 587 04",
			expected:   "+4748458704",
			shouldFail: false,
		},
		{
			name:       "Number with dashes",
			input:      "484-587-04",
			expected:   "+4748458704",
			shouldFail: false,
		},
		{
			name:       "Already formatted with +47",
			input:      "+4748458704",
			expected:   "+4748458704",
			shouldFail: false,
		},
		{
			name:       "Mixed formatting",
			input:      "+47 484-587 04",
			expected:   "+4748458704",
			shouldFail: false,
		},
		{
			name:       "Leading/trailing whitespace",
			input:      "  48458704  ",
			expected:   "+4748458704",
			shouldFail: false,
		},
		// Invalid formats
		{
			name:       "Too short",
			input:      "4845870",
			shouldFail: true,
		},
		{
			name:       "Too long",
			input:      "484587046",
			shouldFail: true,
		},
		{
			name:       "Contains letters",
			input:      "484587ab",
			shouldFail: true,
		},
		{
			name:       "Contains special characters",
			input:      "4845870*4",
			shouldFail: true,
		},
		{
			name:       "Empty string",
			input:      "",
			shouldFail: true,
		},
		{
			name:       "Only spaces",
			input:      "   ",
			shouldFail: true,
		},
		{
			name:       "Wrong country code",
			input:      "+4648458704",
			shouldFail: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := formatPhoneNumber(tt.input)

			if tt.shouldFail {
				if err == nil {
					t.Errorf("Expected error for input '%s', but got none", tt.input)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error for input '%s': %v", tt.input, err)
				}
				if result != tt.expected {
					t.Errorf("Expected '%s', but got '%s'", tt.expected, result)
				}
			}
		})
	}
}

func TestValidateEmail(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		shouldFail bool
	}{
		// Valid emails
		{
			name:       "Standard email",
			input:      "test@example.com",
			shouldFail: false,
		},
		{
			name:       "Norwegian email",
			input:      "ola.nordmann@ntnu.no",
			shouldFail: false,
		},
		{
			name:       "Email with subdomain",
			input:      "student@mail.ntnu.no",
			shouldFail: false,
		},
		{
			name:       "Email with numbers",
			input:      "user123@domain.com",
			shouldFail: false,
		},
		{
			name:       "Email with plus sign",
			input:      "user+tag@domain.com",
			shouldFail: false,
		},
		{
			name:       "Minimum valid email",
			input:      "a@b.c",
			shouldFail: false,
		},
		{
			name:       "Long domain",
			input:      "test@very.long.domain.example.com",
			shouldFail: false,
		},
		// Invalid emails
		{
			name:       "Missing @ symbol",
			input:      "testexample.com",
			shouldFail: true,
		},
		{
			name:       "Missing domain extension",
			input:      "test@example",
			shouldFail: true,
		},
		{
			name:       "Missing domain",
			input:      "test@",
			shouldFail: true,
		},
		{
			name:       "Missing local part",
			input:      "@example.com",
			shouldFail: true,
		},
		{
			name:       "Empty email",
			input:      "",
			shouldFail: true,
		},
		{
			name:       "Only spaces",
			input:      "   ",
			shouldFail: true,
		},
		{
			name:       "Too short",
			input:      "a@b",
			shouldFail: true,
		},
		{
			name:       "Multiple @ symbols",
			input:      "test@@example.com",
			shouldFail: false, // Our validation doesn't check for this
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateEmail(tt.input)

			if tt.shouldFail {
				if err == nil {
					t.Errorf("Expected error for email '%s', but got none", tt.input)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error for email '%s': %v", tt.input, err)
				}
			}
		})
	}
}

func TestIsOfferAccepted(t *testing.T) {
	tests := []struct {
		name           string
		status         string
		expectedAccept bool
	}{
		// Accepted variations
		{
			name:           "Standard acceptance",
			status:         "Tilbud, takket ja",
			expectedAccept: true,
		},
		{
			name:           "Case insensitive (uppercase)",
			status:         "TILBUD, TAKKET JA",
			expectedAccept: true,
		},
		{
			name:           "Case insensitive (mixed case)",
			status:         "Tilbud, Takket Ja",
			expectedAccept: true,
		},
		{
			name:           "With extra whitespace",
			status:         "  Tilbud, takket ja  ",
			expectedAccept: true,
		},
		{
			name:           "Different spacing",
			status:         "Tilbud,takket ja",
			expectedAccept: true,
		},
		{
			name:           "Without comma",
			status:         "Tilbud takket ja",
			expectedAccept: true,
		},
		// Rejected variations
		{
			name:           "Automatic rejection",
			status:         "Automatisk avslag",
			expectedAccept: false,
		},
		{
			name:           "Declined offer",
			status:         "Tilbud, takket nei",
			expectedAccept: false,
		},
		{
			name:           "Empty status",
			status:         "",
			expectedAccept: false,
		},
		{
			name:           "Only spaces",
			status:         "   ",
			expectedAccept: false,
		},
		{
			name:           "Partial match",
			status:         "takket ja",
			expectedAccept: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isOfferAccepted(tt.status)
			if result != tt.expectedAccept {
				t.Errorf("Expected %v for status '%s', got %v",
					tt.expectedAccept, tt.status, result)
			}
		})
	}
}

func TestParse_ValidData(t *testing.T) {
	csvContent := `Navn,Telefon,E-postadresse,Campus,Stilling,Intervjutid,Intervjusted,Prioritet,Status,Søkers rangering,Intervjuer satt,Kommentar
Ola Nordmann,40123456,ola.nordmann@ntnu.no,NTNU Dragvoll,Skrivende journalist i Under Dusken,01.01.2000 00:00,"",Vil ha,"Tilbud, takket ja",1 av 1,1 av 1,""
Kari Hansen,91234567,kari.hansen@ntnu.no,NTNU Gløshaugen,Fotograf i Under Dusken,01.01.2000 00:00,"",Vil ha,"Tilbud, takket ja",1 av 1,1 av 1,""
Per Olsen,45678901,per.olsen@ntnu.no,NTNU Dragvoll,Illustratør,01.01.2000 00:00,"",Vil ikke ha,Automatisk avslag,1 av 1,1 av 1,""
Ingrid Berg,98765432,ingrid.berg@ntnu.no,NTNU Gløshaugen,Radiotekniker,01.01.2000 00:00,"",Vil ha,"Tilbud, takket ja",1 av 1,1 av 1,""`

	csvFile := createTestCSV(t, csvContent)

	applicants, err := Parse(csvFile)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(applicants) != 4 {
		t.Errorf("Expected 4 applicants, got %d", len(applicants))
	}

	// Validate each applicant
	expectedNames := []string{"Ola Nordmann", "Kari Hansen", "Per Olsen", "Ingrid Berg"}
	for i, applicant := range applicants {
		validateApplicant(t, applicant, expectedNames[i])
	}

	// Check specific applicant details
	ola := applicants[0]
	if ola.FirstName != "Ola" {
		t.Errorf("Expected first name 'Ola', got '%s'", ola.FirstName)
	}
	if ola.LastName != "Nordmann" {
		t.Errorf("Expected last name 'Nordmann', got '%s'", ola.LastName)
	}
	if !ola.AcceptedOffer {
		t.Errorf("Ola should have accepted the offer")
	}

	// Check rejection
	per := applicants[2]
	if per.AcceptedOffer {
		t.Errorf("Per should not have accepted the offer")
	}
}

func TestParse_MixValidInvalidData(t *testing.T) {
	csvContent := `Navn,Telefon,E-postadresse,Campus,Stilling,Intervjutid,Intervjusted,Prioritet,Status,Søkers rangering,Intervjuer satt,Kommentar
Ola Nordmann,40123456,ola.nordmann@ntnu.no,NTNU Dragvoll,Radiotekniker,01.01.2000 00:00,"",Vil ha,"Tilbud, takket ja",1 av 1,1 av 1,""
,91234567,kari@ntnu.no,NTNU Gløshaugen,Fotograf i Under Dusken,01.01.2000 00:00,"",Vil ha,"Tilbud, takket ja",1 av 1,1 av 1,""
Per Olsen,invalid-phone,per@ntnu.no,NTNU Dragvoll,IT-utvikler,01.01.2000 00:00,"",Vil ha,"Tilbud, takket ja",1 av 1,1 av 1,""
Ingrid Berg,98765432,invalid-email,NTNU Gløshaugen,Radiojournalist - Kultur,01.01.2000 00:00,"",Vil ha,"Tilbud, takket ja",1 av 1,1 av 1,""
Lars Hansen,45678901,lars@ntnu.no,NTNU Dragvoll,Økonomimedarbeider,01.01.2000 00:00,"",Vil ha,"Tilbud, takket ja",1 av 1,1 av 1,""`

	csvFile := createTestCSV(t, csvContent)

	applicants, err := Parse(csvFile)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	// There should be two valid applicants (Ola and Lars)
	if len(applicants) != 2 {
		t.Errorf("Expected 2 valid applicants, got %d", len(applicants))
	}

	expectedNames := []string{"Ola Nordmann", "Lars Hansen"}
	for i, applicant := range applicants {
		if applicant.Name != expectedNames[i] {
			t.Errorf("Expected applicant %d name '%s', got '%s'",
				i, expectedNames[i], applicant.Name)
		}
	}
}

func TestParse_ComplexNames(t *testing.T) {
	csvContent := `Navn,Telefon,E-postadresse,Campus,Stilling,Intervjutid,Intervjusted,Prioritet,Status,Søkers rangering,Intervjuer satt,Kommentar
Ola Peder Nordmann,40123456,ola.nordmann@ntnu.no,NTNU Dragvoll,Skrivende journalist i Under Dusken,01.01.2000 00:00,"",Vil ha,"Tilbud, takket ja",1 av 1,1 av 1,""
Kari Anne Solberg Hansen,91234567,kari@example.com,NTNU Gløshaugen,Grafisk designer - Under Dusken,01.01.2000 00:00,"",Vil ha,"Tilbud, takket ja",1 av 1,1 av 1,""
Lars Berg-Eriksen,45678901,lars@example.com,NTNU Dragvoll,Økonomimedarbeider,01.01.2000 00:00,"",Vil ha,"Tilbud, takket ja",1 av 1,1 av 1,""
Anna von Bergen,98765432,anna@example.com,NTNU Gløshaugen,IT-utvikler,01.01.2000 00:00,"",Vil ha,"Tilbud, takket ja",1 av 1,1 av 1,""`

	csvFile := createTestCSV(t, csvContent)

	applicants, err := Parse(csvFile)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	tests := []struct {
		index     int
		firstName string
		lastName  string
	}{
		{0, "Ola", "Peder Nordmann"},
		{1, "Kari", "Anne Solberg Hansen"},
		{2, "Lars", "Berg-Eriksen"},
		{3, "Anna", "von Bergen"},
	}

	for _, tt := range tests {
		applicant := applicants[tt.index]
		if applicant.FirstName != tt.firstName {
			t.Errorf("Applicant %d: expected first name '%s', got '%s'",
				tt.index, tt.firstName, applicant.FirstName)
		}
		if applicant.LastName != tt.lastName {
			t.Errorf("Applicant %d: expected last name '%s', got '%s'",
				tt.index, tt.lastName, applicant.LastName)
		}
	}
}

func TestParse_PhoneNumberVariations(t *testing.T) {
	csvContent := `Navn,Telefon,E-postadresse,Campus,Stilling,Intervjutid,Intervjusted,Prioritet,Status,Søkers rangering,Intervjuer satt,Kommentar
Ola Nordmann,47381378,applicant1@example.com,NTNU Dragvoll,Role1,01.01.2000 00:00,"",Vil ha,"Tilbud, takket ja",1 av 1,1 av 1,""
Kari Hansen,473 813 78,applicant2@example.com,NTNU Gløshaugen,Role2,01.01.2000 00:00,"",Vil ha,"Tilbud, takket ja",1 av 1,1 av 1,""
Per Olsen,473-813-78,applicant3@example.com,NTNU Dragvoll,Role3,01.01.2000 00:00,"",Vil ha,"Tilbud, takket ja",1 av 1,1 av 1,""
Lars Berg,+4747381378,applicant4@example.com,NTNU Gløshaugen,Role4,01.01.2000 00:00,"",Vil ha,"Tilbud, takket ja",1 av 1,1 av 1,""
Ingrid Solberg, 473 813 78 ,applicant5@example.com,NTNU Dragvoll,Role5,01.01.2000 00:00,"",Vil ha,"Tilbud, takket ja",1 av 1,1 av 1,""`

	csvFile := createTestCSV(t, csvContent)

	applicants, err := Parse(csvFile)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(applicants) != 5 {
		t.Errorf("Expected 5 applicants, got %d", len(applicants))
	}

	// All the applicants should have the same formatted phone number
	expectedPhone := "+4747381378"
	for i, applicant := range applicants {
		if applicant.PhoneNumber != expectedPhone {
			t.Errorf("Applicant %d: expected phone number '%s', got '%s'",
				i, expectedPhone, applicant.PhoneNumber)
		}
	}
}

func TestParse_ErrorHandling(t *testing.T) {
	tests := []struct {
		name        string
		csvContent  string
		expectError bool
		description string
	}{
		{
			name: "Missing required columns",
			csvContent: `Navn,Telefon,E-postadresse,Campus,Stilling
Ola Nordmann,40123456,ola@example.com,NTNU Dragvoll,Journalist i Under Dusken`,
			expectError: true,
			description: "Should fail when Status column is missing",
		},
		{
			name:        "Empty CSV with headers only",
			csvContent:  `Navn,Telefon,E-postadresse,Campus,Stilling,Intervjutid,Intervjusted,Prioritet,Status,Søkers rangering,Intervjuer satt,Kommentar`,
			expectError: true,
			description: "Should fail when there are no data rows",
		},
		{
			name: "All invalid rows",
			csvContent: `Navn,Telefon,E-postadresse,Campus,Stilling,Intervjutid,Intervjusted,Prioritet,Status,Søkers rangering,Intervjuer satt,Kommentar
,46527213,ola@example.com,NTNU Dragvoll,Journalist i Under Dusken,01.01.2000 00:00,"",Vil ha,"Tilbud, takket ja",1 av 1,1 av 1,""
Kari,invalid-phone,kari@example.com,NTNU Gløshaugen,Grafisk designer - iBok,01.01.2000 00:00,"",Vil ha,"Tilbud, takket ja",1 av 1,1 av 1,""
Per Olsen,48204436,invalid-email,NTNU Dragvoll,Fotograf i Under Dusken,01.01.2000 00:00,"",Vil ha,"Tilbud, takket ja",1 av 1,1 av 1,""`,
			expectError: true,
			description: "Should fail when all rows are invalid",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			csvFile := createTestCSV(t, tt.csvContent)

			_, err := Parse(csvFile)

			if tt.expectError && err == nil {
				t.Errorf("Expected error but got none: %s", tt.description)
			}
			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

func TestParse_SemesterData(t *testing.T) {
	tests := []struct {
		name                string
		fileName            string
		expectedMinTotal    int
		expectedMinAccepted int
		description         string
	}{
		{
			name:                "Spring 2025 dataset",
			fileName:            "../../testdata/applicants-spring-2025.csv",
			expectedMinTotal:    1,
			expectedMinAccepted: 1,
			description:         "Full dataset from spring 2025",
		},
		{
			name:                "Fall 2024 dataset",
			fileName:            "../../testdata/applicants-fall-2024.csv",
			expectedMinTotal:    10,
			expectedMinAccepted: 5,
			description:         "Full dataset from fall 2024",
		},
		{
			name:                "Spring 2024 dataset",
			fileName:            "../../testdata/applicants-spring-2024.csv",
			expectedMinTotal:    5,
			expectedMinAccepted: 3,
			description:         "Full dataset from spring 2024",
		},
		{
			name:                "Fall 2023 dataset",
			fileName:            "../../testdata/applicants-fall-2023.csv",
			expectedMinTotal:    8,
			expectedMinAccepted: 4,
			description:         "Full dataset from fall 2023",
		},
		{
			name:                "Spring 2023 dataset",
			fileName:            "../../testdata/applicants-spring-2023.csv",
			expectedMinTotal:    3,
			expectedMinAccepted: 2,
			description:         "Full dataset from spring 2023",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Skip if file doesn't exist (for CI)
			if _, err := os.Stat(tt.fileName); os.IsNotExist(err) {
				t.Skipf("Test data file %s not found: %s", tt.fileName, tt.description)
				return
			}

			t.Logf("Testing with %s: %s", tt.fileName, tt.description)

			applicants, err := Parse(tt.fileName)
			if err != nil {
				t.Fatalf("Failed to parse %s: %v", tt.fileName, err)
			}

			// Validate total count
			if len(applicants) < tt.expectedMinTotal {
				t.Errorf("Expected at least %d total applicants from %s, got %d",
					tt.expectedMinTotal, tt.fileName, len(applicants))
			}

			// Validate all applicants have required fields
			for i, applicant := range applicants {
				if applicant.Name == "" {
					t.Errorf("Applicant %d has empty name", i)
				}
				if applicant.Username == "" {
					t.Errorf("Applicant %d (%s) has empty username", i, applicant.Name)
				}
				if utf8.RuneCountInString(applicant.Username) != 7 {
					t.Errorf("Applicant %d (%s) has invalid username length: %d characters",
						i, applicant.Name, utf8.RuneCountInString(applicant.Username))
				}
				if !strings.HasPrefix(applicant.PhoneNumber, "+47") {
					t.Errorf("Applicant %d (%s) has invalid phone number format: %s",
						i, applicant.Name, applicant.PhoneNumber)
				}
				if applicant.Email == "" {
					t.Errorf("Applicant %d (%s) has empty email", i, applicant.Name)
				}
				if applicant.Position == "" {
					t.Errorf("Applicant %d (%s) has empty position", i, applicant.Name)
				}
			}

			// Test filtering
			accepted := FilterAccepted(applicants)
			if len(accepted) < tt.expectedMinAccepted {
				t.Errorf("Expected at least %d accepted applicants from %s, got %d",
					tt.expectedMinAccepted, tt.fileName, len(accepted))
			}
		})
	}
}

func TestParse_NonExistentFile(t *testing.T) {
	_, err := Parse("this-file-does-not-exist.csv")
	if err == nil {
		t.Errorf("Expected error for non-existent file")
	}
	if !strings.Contains(err.Error(), "failed to open CSV file") {
		t.Errorf("Expected 'failed top open CSV file' error, got %v", err)
	}
}

func TestParse_InvalidCSVStructure(t *testing.T) {
	invalidCSV := `This is not a CSV file
	It has no proper structure
	And should cause parsing issues`

	csvFile := createTestCSV(t, invalidCSV)

	_, err := Parse(csvFile)
	if err == nil {
		t.Errorf("Expected error for invalid CSV structure")
	}
}

func TestFilterAccepted(t *testing.T) {
	applicants := []Applicant{
		{Name: "Ola Nordmann", AcceptedOffer: true, Position: "Journalist i Under Dusken"},
		{Name: "Kari Hansen", AcceptedOffer: false, Position: "Grafisk designer - Under Dusken"},
		{Name: "Per Olsen", AcceptedOffer: true, Position: "IT-utvikler"},
		{Name: "Ingrid Berg", AcceptedOffer: false, Position: "Personalsjef - Studentmediene"},
		{Name: "Lars Hansen", AcceptedOffer: true, Position: "Radiotekniker"},
	}

	accepted := FilterAccepted(applicants)

	if len(accepted) != 3 {
		t.Errorf("Expected 3 accepted applicants, got %d", len(accepted))
	}

	expectedNames := []string{"Ola Nordmann", "Per Olsen", "Lars Hansen"}
	for i, applicant := range accepted {
		if applicant.Name != expectedNames[i] {
			t.Errorf("Expected accepted applicant %d name '%s', got '%s'",
				i, expectedNames[i], applicant.Name)
		}
		if !applicant.AcceptedOffer {
			t.Errorf("Applicant %s should have AcceptedOffer=true", applicant.Name)
		}
	}
}

func TestFilterAccepted_EmptySlice(t *testing.T) {
	var applicant []Applicant
	accepted := FilterAccepted(applicant)

	if len(accepted) != 0 {
		t.Errorf("Expected 0 accepted applicants from empty slice, got %d", len(accepted))
	}
}

func TestFilterAccepted_NoneAccepted(t *testing.T) {
	applicants := []Applicant{
		{Name: "Ola Nordmann", AcceptedOffer: false},
		{Name: "Kari Hansen", AcceptedOffer: false},
	}

	accepted := FilterAccepted(applicants)

	if len(accepted) != 0 {
		t.Errorf("Expected 0 accepted applicants, got %d", len(accepted))
	}
}

func TestFilterAccepted_AllAccepted(t *testing.T) {
	applicants := []Applicant{
		{Name: "Ola Nordmann", AcceptedOffer: true},
		{Name: "Kari Hansen", AcceptedOffer: true},
	}

	accepted := FilterAccepted(applicants)

	if len(accepted) != 2 {
		t.Errorf("Expected 2 accepted applicants, got %d", len(accepted))
	}
}

func Benchmark_SmallDataset(b *testing.B) {
	csvContent := `Navn,Telefon,E-postadresse,Campus,Stilling,Intervjutid,Intervjusted,Prioritet,Status,Søkers rangering,Intervjuer satt,Kommentar
Ola Nordmann,42348278,ola@example.com,NTNU Dragvoll,Journalist i Under Dusken,01.01.2000 00:00,"",Vil ha,"Tilbud, takket ja",1 av 1,1 av 1,""
Kari Hansen,92653921,kari@example.com,NTNU Gløshaugen,Grafisk designer - Under Dusken,01.01.2000 00:00,"",Vil ha,"Tilbud, takket ja",1 av 1,1 av 1,""
Per Olsen,41223344,per@example.com,NTNU Dragvoll,IT-utvikler,01.01.2000 00:00,"",Vil ikke ha,Avslag,1 av 1,1 av 1,""`

	tmpDir := b.TempDir()
	csvFile := filepath.Join(tmpDir, "benchmark_small_dataset.csv")
	err := os.WriteFile(csvFile, []byte(csvContent), 0644)
	if err != nil {
		b.Fatalf("Failed to create benchmark CSV file: %v", err)
	}

	for b.Loop() {
		_, err := Parse(csvFile)
		if err != nil {
			b.Fatalf("Parse failed: %v", err)
		}
	}
}

func BenchmarkFormatPhoneNumber(b *testing.B) {
	phoneNumbers := []string{
		"48458704",
		"484 58 704",
		"484-58-704",
		"+4748458704",
		" 484 58 704 ",
	}

	for i := 0; b.Loop(); i++ {
		phoneNumber := phoneNumbers[i%len(phoneNumbers)]
		_, _ = formatPhoneNumber(phoneNumber)
	}
}

func BenchmarkFilterAccepted(b *testing.B) {
	applicants := make([]Applicant, 1000)

	for i := range 1000 {
		applicants[i] = Applicant{
			Name:          fmt.Sprintf("Person %d", i),
			AcceptedOffer: i%3 == 0, // Every third applicant accepted
		}
	}

	b.ResetTimer()
	for b.Loop() {
		_ = FilterAccepted(applicants)
	}
}
