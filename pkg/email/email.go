package email

import (
	// "context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	// "github.com/bentduso/hermes/internal/config"
	// "github.com/bentduso/hermes/internal/graph"
	"github.com/bentduso/hermes/pkg/logger"
	"github.com/bentduso/hermes/pkg/paths"
	// "github.com/microsoftgraph/msgraph-sdk-go/models"
	// users "github.com/microsoftgraph/msgraph-sdk-go/users"
)

// EmailData represents the data needed to send an email
type EmailData struct {
	ToAddress   string
	Subject     string
	Body        string
	IsHTML      bool
	FromAddress string // The email address of the user to send from
}

// WelcomeEmailAssignment represents a user's welcome email details for PowerShell script
type WelcomeEmailAssignment struct {
	UserName      string `json:"userName"`
	DisplayName   string `json:"displayName"`
	PrincipalName string `json:"principalName"`
	PersonalEmail string `json:"personalEmail"`
	TempPassword  string `json:"tempPassword"`
	WorkEmail     string `json:"workEmail"`
}

// WelcomeEmailBatch represents a batch of welcome email assignments
type WelcomeEmailBatch struct {
	Assignments []WelcomeEmailAssignment `json:"assignments"`
	Metadata    WelcomeEmailMetadata     `json:"metadata"`
}

// WelcomeEmailMetadata contains metadata about the batch
type WelcomeEmailMetadata struct {
	GeneratedAt  string `json:"generatedAt"`
	TotalUsers   int    `json:"totalUsers"`
	Domain       string `json:"domain"`
	Organization string `json:"organization"`
}

// WelcomeEmailHandler manages PowerShell script generation for welcome emails
type WelcomeEmailHandler struct {
	batchFile   string
	assignments []WelcomeEmailAssignment
	logger      *logger.Logger
}

// NewWelcomeEmailHandler creates a new welcome email handler.
func NewWelcomeEmailHandler(batchFile string) *WelcomeEmailHandler {
	// Create a development logger for this package
	appLogger, err := logger.NewDevelopment()

	if err != nil {
		// Fallback to a basic logger if development logger fails
		appLogger, _ = logger.NewConsole(logger.LevelInfo, "")
	}

	return &WelcomeEmailHandler{
		batchFile:   batchFile,
		assignments: make([]WelcomeEmailAssignment, 0),
		logger:      appLogger,
	}
}

// NewWelcomeEmailHandlerWithLogger creates a new welcome email handler with a provided logger.
func NewWelcomeEmailHandlerWithLogger(batchFile string, appLogger *logger.Logger) *WelcomeEmailHandler {
	return &WelcomeEmailHandler{
		batchFile:   batchFile,
		assignments: make([]WelcomeEmailAssignment, 0),
		logger:      appLogger,
	}
}

// Close properly closes the logger resources.
func (h *WelcomeEmailHandler) Close() error {
	if h.logger != nil {
		return h.logger.Close()
	}

	return nil
}

// AddWelcomeEmailAssignment adds a user to the welcome email batch
func (h *WelcomeEmailHandler) AddWelcomeEmailAssignment(userName, displayName, principalName, personalEmail, tempPassword, domain string) {
	workEmail := fmt.Sprintf("%s@%s", userName, domain)

	assignment := WelcomeEmailAssignment{
		UserName:      userName,
		DisplayName:   displayName,
		PrincipalName: principalName,
		PersonalEmail: personalEmail,
		TempPassword:  tempPassword,
		WorkEmail:     workEmail,
	}

	h.assignments = append(h.assignments, assignment)

	h.logger.Info("Added welcome email assignment",
		"display_name", displayName,
		"personal_email", personalEmail,
		"work_email", workEmail,
	)
}

// GetPendingAssignmentsSummary returns a summary of pending welcome email assignments
func (h *WelcomeEmailHandler) GetPendingAssignmentsSummary() string {
	if len(h.assignments) == 0 {
		return "No pending welcome email assignments"
	}

	var summary strings.Builder
	summary.WriteString(fmt.Sprintf("Pending welcome email assignments: %d users\n", len(h.assignments)))

	for _, assignment := range h.assignments {
		summary.WriteString(fmt.Sprintf("  - %s (%s) -> %s\n",
			assignment.DisplayName, assignment.PrincipalName, assignment.PersonalEmail))
	}

	return summary.String()
}

// SaveWelcomeEmailBatch saves the batch to a JSON file
func (h *WelcomeEmailHandler) SaveWelcomeEmailBatch(domain string) error {
	if len(h.assignments) == 0 {
		h.logger.Info("No welcome email assignments to save")

		return nil
	}

	// Ensure batch directory exists
	batchDir := filepath.Join("tmp", "batch")
	if err := os.MkdirAll(batchDir, 0755); err != nil {
		h.logger.Error("Failed to create batch directory",
			"directory", batchDir,
			"error", err,
		)

		return fmt.Errorf("failed to create batch directory: %w", err)
	}

	// Save to JSON file in tmp/batch directory
	batchPath := filepath.Join(batchDir, h.batchFile)

	batch := WelcomeEmailBatch{
		Assignments: h.assignments,
		Metadata: WelcomeEmailMetadata{
			GeneratedAt:  time.Now().Format(time.RFC3339), // Using current time in proper format
			TotalUsers:   len(h.assignments),
			Domain:       domain,
			Organization: "Studentmediene",
		},
	}

	file, err := os.Create(batchPath)
	if err != nil {
		h.logger.Error("Failed to create batch file",
			"batch_path", batchPath,
			"error", err,
		)

		return fmt.Errorf("failed to create batch file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(batch); err != nil {
		h.logger.Error("Failed to encode batch to JSON",
			"batch_path", batchPath,
			"error", err,
		)

		return fmt.Errorf("failed to encode batch to JSON: %w", err)
	}

	h.logger.Info("Welcome email batch saved",
		"batch_path", batchPath,
		"total_assignments", len(h.assignments),
		"domain", domain,
	)

	return nil
}

// SaveBatch is an alias for SaveWelcomeEmailBatch for consistency with EmailSecurityGroupHandler
func (h *WelcomeEmailHandler) SaveBatch() error {
	return h.SaveWelcomeEmailBatch("studentmediene.no")
}

// GenerateWelcomeEmailPowerShellScript generates a PowerShell script to send welcome emails
func (h *WelcomeEmailHandler) GenerateWelcomeEmailPowerShellScript(scriptFile, domain string) error {
	if len(h.assignments) == 0 {
		h.logger.Info("No welcome email assignments to generate script for")

		return nil
	}

	outputDir := paths.ResolveOutputDir()
	scriptPath := filepath.Join(outputDir, scriptFile)

	h.logger.Debug("Generating PowerShell script",
		"script_path", scriptPath,
		"output_dir", outputDir,
		"assignments_count", len(h.assignments),
	)

	script := h.buildPowerShellScript(domain)

	// Create file with UTF-8 encoding with BOM to ensure PowerShell correctly handles Norwegian characters
	file, err := os.Create(scriptPath)
	if err != nil {
		h.logger.Error("Failed to create PowerShell script file",
			"script_path", scriptPath,
			"error", err,
		)

		return fmt.Errorf("failed to create PowerShell script: %w", err)
	}
	defer file.Close()

	// Write UTF-8 BOM (Byte Order Mark)
	bom := []byte{0xEF, 0xBB, 0xBF}
	if _, err := file.Write(bom); err != nil {
		h.logger.Error("Failed to write BOM to PowerShell script",
			"script_path", scriptPath,
			"error", err,
		)

		return fmt.Errorf("failed to write BOM to PowerShell script: %w", err)
	}

	// Write script content with UTF-8 encoding
	if _, err := file.WriteString(script); err != nil {
		h.logger.Error("Failed to write PowerShell script content",
			"script_path", scriptPath,
			"error", err,
		)

		return fmt.Errorf("failed to write PowerShell script: %w", err)
	}

	h.logger.Info("Welcome email PowerShell script generated",
		"script_path", scriptPath,
		"domain", domain,
		"assignments_count", len(h.assignments),
	)

	return nil
}

// buildPowerShellScript builds the PowerShell script content
func (h *WelcomeEmailHandler) buildPowerShellScript(domain string) string {
	h.logger.Debug("Building PowerShell script content",
		"domain", domain,
		"assignments_count", len(h.assignments),
	)

	var script strings.Builder

	// Script header
	script.WriteString(`# Welcome Email Sender Script
# This script sends welcome emails to new users with their login credentials

[CmdletBinding()]
param()

# Check if Microsoft.Graph module is installed
if (!(Get-Module -ListAvailable -Name Microsoft.Graph)) {
    Write-Information "Microsoft.Graph module not found. Installing..." -InformationAction Continue
    Install-Module -Name Microsoft.Graph -Scope CurrentUser -Force
}

# Connect to Microsoft Graph
Write-Information "Connecting to Microsoft Graph..." -InformationAction Continue
Connect-MgGraph -Scopes "Mail.Send", "User.Read.All"

# Check connection
$script:context = Get-MgContext
if ($null -eq $script:context) {
    Write-Error "Failed to connect to Microsoft Graph"
    exit 1
}

Write-Information "Connected to Microsoft Graph as: $($script:context.Account)" -InformationAction Continue

# Function to send welcome email
function Send-WelcomeEmail {
    [CmdletBinding()]
    param(
        [Parameter(Mandatory)]
        [string]$ToEmail,

        [Parameter(Mandatory)]
        [string]$UserName,

        [Parameter(Mandatory)]
        [string]$DisplayName,

        [Parameter(Mandatory)]
        [string]$PrincipalName,

        [Parameter(Mandatory)]
        [SecureString]$TempPassword,

        [Parameter(Mandatory)]
        [string]$WorkEmail
    )

    $subject = "Velkommen til Studentmediene i Trondheim AS - Din nye bruker"

    # Convert SecureString to plain text for email display
    $BSTR = [System.Runtime.InteropServices.Marshal]::SecureStringToBSTR($TempPassword)
    $PlainPassword = [System.Runtime.InteropServices.Marshal]::PtrToStringAuto($BSTR)
    [System.Runtime.InteropServices.Marshal]::ZeroFreeBSTR($BSTR)

    $bodyHTML = @"
<html>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333;">
    <div style="max-width: 600px; margin: 0 auto; padding: 20px;">
        <div style="text-align: center; margin-bottom: 20px;">
            <img src="https://studentmediene.no/sm.73cbb14c.png" alt="Studentmediene Logo" style="max-width: 200px;" />
        </div>
        <h2 style="color: #2c3e50; border-bottom: 2px solid #3498db; padding-bottom: 10px;">Velkommen til Studentmediene!</h2>
        <p>Hei <strong>$DisplayName</strong>,</p>
        <p>Gratulerer og velkommen til oss. I annledning ditt opptak i SM har vi lagd en Microsoft 365 bruker:</p>
        <div style="background-color: #f8f9fa; border-left: 4px solid #3498db; padding: 15px; margin: 20px 0;">
            <h3 style="margin-top: 0; color: #2c3e50;">Brukerinformasjon</h3>
            <ul style="list-style: none; padding: 0;">
                <li style="margin: 8px 0;"><strong>Brukernavn:</strong> $UserName</li>
                <li style="margin: 8px 0;"><strong>Din nye studentmediene e-post adresse:</strong> $WorkEmail</li>
                <li style="margin: 8px 0;"><strong>Brukernavn til innlogging:</strong> $PrincipalName</li>
                <li style="margin: 8px 0;"><strong>Midlertidig passord:</strong> <span style="background-color: #e9ecef; padding: 2px 6px; font-family: monospace;">$PlainPassword</span></li>
            </ul>
        </div>
        <div style="background-color: #fff3cd; border-left: 4px solid #ffc107; padding: 15px; margin: 20px 0;">
            <h4 style="margin-top: 0; color: #856404;">Viktig neste steg:</h4>
            <ol>
                <li>Logg inn på <a href= "https://www.office.com/">Microsoft 365</a> med brukernavnet <strong>$PrincipalName</strong> og passordet <strong>$PlainPassword</strong></li>
                <li><strong>Fullfør endring av passord</strong> </li>
                <li>Sett opp tofaktorautentisering med Microsoft Authenticator</li>
                <li>Bli kjent med systemene og dobbeltsjekk at kontaktinformasjonen din er korrekt.</li>
            </ol>
        </div>
        <p>Har du noen spørsmål eller er det noe som ikke stemmer? Ta kontakt med seksjonlederen din eller IT-helpdesken: <a href="mailto:hjelp@studentmediene.no"> hjelp@studentmediene.no</a></p>
        <hr style="border: none; border-top: 1px solid #eee; margin: 30px 0;">
        <p style="color: #6c757d; font-size: 14px;">
            Med vennelig hilsen,<br>
            <strong>Studentmedienes IT seksjon</strong><br>
            <em>Dette er en autogenerert e-post. Ikke svar på denne e-posten.</em>
        </p>
    </div>
</body>
</html>
"@

    try {
        $messageParams = @{
            Message = @{
                Subject = $subject
                Body = @{
                    ContentType = "HTML"
                    Content = $bodyHTML
                }
                ToRecipients = @(
                    @{
                        EmailAddress = @{
                            Address = $ToEmail
                        }
                    }
                )
            }
            SaveToSentItems = $true
        }

        # Get current user ID instead of using "me"
        $currentUser = Get-MgUser -Filter "userPrincipalName eq '$($script:context.Account)'"
        Send-MgUserMail -UserId $currentUser.Id -BodyParameter $messageParams
        Write-Information "Welcome email sent to $DisplayName ($ToEmail)" -InformationAction Continue
        return $true
    }
    catch {
        Write-Error "Failed to send email to $DisplayName ($ToEmail): $($_.Exception.Message)"
        return $false
    }
    finally {
        if ($PlainPassword) {
            $PlainPassword = $null
        }
    }
}

# Helper function to create secure string from plain text
function ConvertTo-SecureStringFromPlainText {
    param([string]$PlainText)
    return ConvertTo-SecureString -String $PlainText -AsPlainText -Force
}

# Process welcome emails
Write-Information "Sending welcome emails..." -InformationAction Continue

$successCount = 0
$failureCount = 0

`)

	// Add email assignments
	for _, assignment := range h.assignments {
		script.WriteString(fmt.Sprintf(`
# Send email to %s
Write-Information "Sending email to %s..." -InformationAction Continue
$%sPassword = ConvertTo-SecureStringFromPlainText -PlainText "%s"
if (Send-WelcomeEmail -ToEmail "%s" -UserName "%s" -DisplayName "%s" -PrincipalName "%s" -TempPassword $%sPassword -WorkEmail "%s") {
    $successCount++
} else {
    $failureCount++
}

Start-Sleep -Seconds 1

`,
			assignment.DisplayName,
			assignment.DisplayName,
			strings.ToLower(strings.ReplaceAll(assignment.UserName, "-", "")), // Generate variable name from username
			assignment.TempPassword,
			assignment.PersonalEmail,
			assignment.UserName,
			assignment.DisplayName,
			assignment.PrincipalName,
			strings.ToLower(strings.ReplaceAll(assignment.UserName, "-", "")), // Same variable name
			assignment.WorkEmail))
	}

	// Script footer
	script.WriteString(`
# Summary
Write-Information "=== WELCOME EMAIL SUMMARY ===" -InformationAction Continue
Write-Output "Total emails processed: $($successCount + $failureCount)"
Write-Output "Successful: $successCount"
Write-Output "Failed: $failureCount"

if ($failureCount -gt 0) {
    Write-Warning "Some emails failed to send. Please check the errors above and retry if necessary."
}

# Disconnect
Write-Information "Disconnecting from Microsoft Graph..." -InformationAction Continue
Disconnect-MgGraph

Write-Information "Welcome email process completed!" -InformationAction Continue
`)

	h.logger.Debug("PowerShell script content built successfully",
		"script_length", len(script.String()),
		"assignments_processed", len(h.assignments),
	)

	return script.String()
}
