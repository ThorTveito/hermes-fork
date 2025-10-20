package csv

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/bentduso/hermes/internal/username"
	"github.com/bentduso/hermes/pkg/logger"
)

// Applicant represents a volunteer applicant parsed from a CSV file.
// It contains all the information needed for the onboarding process.
type Applicant struct {
	Name          string // Full name as provided in CSV (e.g., "Ola Peder Nordmann")
	FirstName     string // First name extracted from Name (e.g., "Ola")
	LastName      string // Last names(s) extracted from Name (e.g., "Peder Nordmann")
	Username      string // Generated username (exactly 7 characters)
	PhoneNumber   string // Norwegian phone number in +47XXXXXXXX format
	Email         string // Applicant's personal email address
	Position      string // Position applied for
	AcceptedOffer bool   // True if applicant accepted the position offer
	Password	  string // Temporary password for onboarding
}

// columnIndices holds the column positions for required CSV fields.
// This is used internally to map CSV columns to struct fields.
type columnIndices struct {
	name     int
	phone    int
	email    int
	position int
	status   int
}

// Parse reads and parses a CSV file containing volunteer applicant data.
// It returns a slice of Applicant structs for all valid applicants found.
//
// The CSV file must contain the following column headers (in Norwegian):
//   - Navn: Full name of the applicant
//   - Telefon: Phone number (Norwegian format)
//   - E-postadresse: Personal email address
//   - Stilling: Position applied for
//   - Status: Application status
//
// Invalid rows are logged and skipped. The function returns an error only
// if the file cannot be read or no valid applicants are found.
//
// For structured logging, you can pass a logger instance by calling ParseWithLogger.
// If no logger is provided, a fallback development logger will be created.
func Parse(filename string) ([]Applicant, error) {
	// Create a fallback logger
	fallbackLogger, err := logger.NewDevelopment()
	if err != nil {
		return nil, fmt.Errorf("failed to create fallback logger: %w", err)
	}
	defer fallbackLogger.Close()

	return ParseWithLogger(filename, fallbackLogger)
}

// ParseWithLogger reads and parses a CSV file with structured logging support.
// This is the main parsing function that provides detailed logging throughout the process.
func ParseWithLogger(filename string, appLogger *logger.Logger) ([]Applicant, error) {
	appLogger.Info("Starting CSV parsing", "filename", filename)

	file, err := os.Open(filename)
	if err != nil {
		appLogger.Error("Failed to open CSV file", "filename", filename, "error", err)
		return nil, fmt.Errorf("failed to open CSV file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.Comma = ','
	reader.TrimLeadingSpace = true

	// Read and validate CSV headers
	appLogger.Debug("Reading CSV headers")
	headers, err := reader.Read()
	if err != nil {
		appLogger.Error("Failed to read CSV headers", "error", err)
		return nil, fmt.Errorf("failed to read CSV headers: %w", err)
	}

	appLogger.Debug("CSV headers found", "headers", headers, "header_count", len(headers))

	// Map column names to indices
	indices := findColumnIndices(headers)
	if err := validateRequiredColumns(indices); err != nil {
		appLogger.Error("CSV column validation failed", "error", err, "indices", indices)
		return nil, err
	}

	appLogger.Info("CSV column mapping successful",
		"name_col", indices.name,
		"phone_col", indices.phone,
		"email_col", indices.email,
		"position_col", indices.position,
		"status_col", indices.status,
	)

	// Parse all data rows
	applicants, err := parseDataRows(reader, indices, appLogger)
	if err != nil {
		return nil, err
	}

	if len(applicants) == 0 {
		appLogger.Error("No valid applicants found in CSV file", "filename", filename)
		return nil, fmt.Errorf("no valid applicants found in CSV file")
	}

	appLogger.Info("CSV parsing completed successfully",
		"filename", filename,
		"valid_applicants", len(applicants),
	)

	return applicants, nil
}

// FilterAccepted returns only applicants who have accepted position offers.
// This function can optionally take a logger for detailed filtering information.
func FilterAccepted(applicants []Applicant) []Applicant {
	return FilterAcceptedWithLogger(applicants, nil)
}

// FilterAcceptedWithLogger returns only applicants who have accepted position offers with logging.
func FilterAcceptedWithLogger(applicants []Applicant, appLogger *logger.Logger) []Applicant {
	if appLogger != nil {
		appLogger.Debug("Filtering accepted applicants", "total_applicants", len(applicants))
	}

	accepted := make([]Applicant, 0)
	rejectedCount := 0

	for _, applicant := range applicants {
		if applicant.AcceptedOffer {
			accepted = append(accepted, applicant)
			if appLogger != nil {
				appLogger.Debug("Applicant accepted offer",
					"name", applicant.Name,
					"position", applicant.Position,
				)
			}
		} else {
			rejectedCount++
			if appLogger != nil {
				appLogger.Debug("Applicant did not accept offer",
					"name", applicant.Name,
					"position", applicant.Position,
				)
			}
		}
	}

	if appLogger != nil {
		appLogger.Info("Filtering completed",
			"total_applicants", len(applicants),
			"accepted", len(accepted),
			"rejected", rejectedCount,
		)
	}

	return accepted
}

// parseDataRows processes all data rows from the CSV reader.
func parseDataRows(reader *csv.Reader, indices columnIndices, appLogger *logger.Logger) ([]Applicant, error) {
	var applicants []Applicant
	rowNumber := 1 // Start at 1 since we already read the header
	maxColumnIndex := getMaxColumnIndex(indices)

	invalidRowCount := 0
	validRowCount := 0

	appLogger.Debug("Starting data row parsing", "max_column_index", maxColumnIndex)

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			appLogger.Error("Error reading CSV row", "row_number", rowNumber, "error", err)
			return nil, fmt.Errorf("error reading CSV row %d: %w", rowNumber, err)
		}

		rowNumber++

		// Skip rows that don't have enough columns
		if len(record) <= maxColumnIndex {
			appLogger.Warn("Row has insufficient columns",
				"row_number", rowNumber,
				"columns_found", len(record),
				"columns_required", maxColumnIndex+1,
			)

			invalidRowCount++
			continue
		}

		// Parse the applicant from this record
		applicant := parseApplicantFromRecord(record, indices, rowNumber, appLogger)
		if applicant != nil {
			applicants = append(applicants, *applicant)
			validRowCount++
			appLogger.Debug("Successfully parsed applicant",
				"row_number", rowNumber,
				"name", applicant.Name,
				"username", applicant.Username,
				"position", applicant.Position,
				"accepted_offer", applicant.AcceptedOffer,
			)
		} else {
			invalidRowCount++
		}
	}

	appLogger.Info("Data row parsing completed",
		"total_rows_processed", rowNumber-1,
		"valid_applicants", validRowCount,
		"invalid_rows", invalidRowCount,
	)

	return applicants, nil
}

// parseApplicantFromRecord converts a single CSV record into an Applicant struct.
// It validates all fields and returns nil if the record is invalid.
func parseApplicantFromRecord(record []string, indices columnIndices, rowNumber int, appLogger *logger.Logger) *Applicant {
	// Extract and validate name
	name := strings.TrimSpace(record[indices.name])
	if name == "" {
		appLogger.Warn("Invalid applicant data: empty name", "row_number", rowNumber)
		return nil
	}

	// Parse name components
	firstName, lastName, err := parseNameComponents(name)
	if err != nil {
		// logger.LogError(fmt.Sprintf("Row %d (%s): %v", rowNumber, name, err))
		appLogger.Warn("Invalid applicant data: name parsing failed",
			"row_number", rowNumber,
			"name", name,
			"error", err,
		)
		return nil
	}

	// Generate username
	username := username.Generate(firstName, lastName)
	if utf8.RuneCountInString(username) != 7 {
		appLogger.Warn("Invalid applicant data: username generation failed",
			"row_number", rowNumber,
			"name", name,
			"username", username,
			"username_length", utf8.RuneCountInString(username),
		)
		return nil
	}

	// Validate and format phone number
	phoneNumber, err := formatPhoneNumber(record[indices.phone])
	if err != nil {
		appLogger.Warn("Invalid applicant data: phone number validation failed",
			"row_number", rowNumber,
			"name", name,
			"phone_input", record[indices.phone],
			"error", err,
		)
		return nil
	}

	// Validate email address
	email := strings.TrimSpace(record[indices.email])
	if err := validateEmail(email); err != nil {
		appLogger.Warn("Invalid applicant data: email validation failed",
			"row_number", rowNumber,
			"name", name,
			"email", email,
			"error", err,
		)
		return nil
	}

	// Extract and validate position
	position := strings.TrimSpace(record[indices.position])
	if position == "" {
		appLogger.Warn("Invalid applicant data: empty position",
			"row_number", rowNumber,
			"name", name,
		)
		return nil
	}

	// Parse application status
	status := strings.TrimSpace(record[indices.status])
	acceptedOffer := isOfferAccepted(status)

	appLogger.Debug("Applicant data parsed successfully",
		"row_number", rowNumber,
		"name", name,
		"username", username,
		"position", position,
		"accepted_offer", acceptedOffer,
		"status", status,
	)

	return &Applicant{
		Name:          name,
		FirstName:     firstName,
		LastName:      lastName,
		Username:      username,
		PhoneNumber:   phoneNumber,
		Email:         email,
		Position:      position,
		AcceptedOffer: acceptedOffer,
	}
}

// findColumnIndices locates the column indices for required fields based on header names.
// It performs case-insensitive matching with Norwegian column names.
func findColumnIndices(headers []string) columnIndices {
	indices := columnIndices{
		name:     -1,
		phone:    -1,
		email:    -1,
		position: -1,
		status:   -1,
	}

	for i, header := range headers {
		header = strings.TrimSpace(strings.ToLower(header))

		switch {
		case strings.Contains(header, "navn"):
			indices.name = i
		case strings.Contains(header, "telefon"):
			indices.phone = i
		case strings.Contains(header, "e-post") || strings.Contains(header, "email"):
			indices.email = i
		case strings.Contains(header, "stilling"):
			indices.position = i
		case strings.Contains(header, "status"):
			indices.status = i
		}
	}

	return indices
}

// validateRequiredColumns checks if all required columns were found in the CSV headers.
func validateRequiredColumns(indices columnIndices) error {
	missing := []string{}

	if indices.name == -1 {
		missing = append(missing, "Navn")
	}
	if indices.phone == -1 {
		missing = append(missing, "Telefon")
	}
	if indices.email == -1 {
		missing = append(missing, "E-postadresse")
	}
	if indices.position == -1 {
		missing = append(missing, "Stilling")
	}
	if indices.status == -1 {
		missing = append(missing, "Status")
	}

	if len(missing) > 0 {
		return fmt.Errorf("missing required columns: %s", strings.Join(missing, ", "))
	}

	return nil
}

// getMaxColumnIndex returns the highest column index needed for parsing.
// This is used to validate that CSV rows have sufficient columns.
func getMaxColumnIndex(indices columnIndices) int {
	max := indices.name
	if indices.phone > max {
		max = indices.phone
	}
	if indices.email > max {
		max = indices.email
	}
	if indices.position > max {
		max = indices.position
	}
	if indices.status > max {
		max = indices.status
	}

	return max
}

// parseNameComponents splits a full name into first and last components.
// It handles compound names (e.g., "Ola Peder Nordmann" -> "Ola", "Peder Nordmann").
func parseNameComponents(name string) (firstName, lastName string, err error) {
	// Trim whitespace first
	name = strings.TrimSpace(name)
	if name == "" {
		return "", "", fmt.Errorf("name must contain at least first and last name")
	}

	nameParts := strings.Fields(name)
	if len(nameParts) < 2 {
		return "", "", fmt.Errorf("name must contain at least first and last name")
	}

	firstName = nameParts[0]
	lastName = strings.Join(nameParts[1:], " ")

	return firstName, lastName, nil
}

// formatPhoneNumber validates and formats Norwegian phone numbers.
// It accepts various input formats and returns a standardized +47XXXXXXXX format.
//
// Accepted input formats:
//   - 12345678 (8 digits)
//   - 123 456 78 (with spaces)
//   - 123-456-78 (with dashes)
//   - +4712345678 (already formatted)
func formatPhoneNumber(phoneNumber string) (string, error) {
	phoneNumber = strings.TrimSpace(phoneNumber)
	if phoneNumber == "" {
		return "", fmt.Errorf("phone number is empty")
	}

	// Remove existing country code and formatting
	phoneNumber = strings.ReplaceAll(phoneNumber, "+47", "")
	phoneNumber = strings.ReplaceAll(phoneNumber, " ", "")
	phoneNumber = strings.ReplaceAll(phoneNumber, "-", "")

	// Validate length (Norwegian phone numbers are 8 digits)
	if utf8.RuneCountInString(phoneNumber) != 8 {
		return "", fmt.Errorf("invalid phone number length %d (expected 8 digits): %s",
			utf8.RuneCountInString(phoneNumber), phoneNumber)
	}

	// Validate all characters are digits
	for _, char := range phoneNumber {
		if char < '0' || char > '9' {
			return "", fmt.Errorf("phone number contains non-digit characters: %s", phoneNumber)
		}
	}

	return "+47" + phoneNumber, nil
}

// validateEmail performs basic email address validation.
// It checks for the presence of @ and . characters as a minimum requirement.
func validateEmail(email string) error {
	email = strings.TrimSpace(email)
	if email == "" {
		return fmt.Errorf("email is empty")
	}

	// Check for @ symbol
	if !strings.Contains(email, "@") {
		return fmt.Errorf("email missing @ symbol: %s", email)
	}

	// Check that there's content before @
	atIndex := strings.Index(email, "@")
	if atIndex == 0 {
		return fmt.Errorf("email missing local part before @: %s", email)
	}

	// Check for domain extension
	if !strings.Contains(email, ".") {
		return fmt.Errorf("email missing domain extension: %s", email)
	}

	// Check for minimum length
	if utf8.RuneCountInString(email) < 5 { // Minimum: a@b.c
		return fmt.Errorf("email too short: %s", email)
	}

	return nil
}

// isOfferAccepted determines if an applicant has accepted a position offer
// based on the status field from the CSV field.
//
// It looks for the Norwegian phrase "tilbud, takket ja" (case-insensitive).
func isOfferAccepted(status string) bool {
	status = strings.ToLower(strings.TrimSpace(status))

	// Remove punctuation and normalize spacing
	normalized := strings.ReplaceAll(status, ",", " ")
	normalized = strings.ReplaceAll(normalized, "-", " ")
	words := strings.Fields(normalized)
	normalized = strings.Join(words, " ")

	return strings.Contains(normalized, "tilbud") && strings.Contains(normalized, "takket ja")
}
