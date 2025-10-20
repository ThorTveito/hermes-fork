package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/bentduso/hermes/internal/config"
	"github.com/bentduso/hermes/internal/graph"
	"github.com/bentduso/hermes/internal/groups"
	"github.com/bentduso/hermes/internal/onboarding"
	"github.com/bentduso/hermes/pkg/email"
	"github.com/bentduso/hermes/pkg/logger"
	"github.com/bentduso/hermes/pkg/paths"
)

const EMAILDOMAIN = "studentmediene.no"

func main() {
	// Command line flags
	var (
		csvFile                = flag.String("csv", "", "Path to CSV file with user data")
		groupMappings          = flag.String("groups", "configs/groups.json", "Path to group mappings JSON file")
		dryRun                 = flag.Bool("dry-run", false, "Run in dry-run mode (no actual changes)")
		verbose                = flag.Bool("verbose", true, "Enable verbose logging")
		domain                 = flag.String("domain", "smint.no", "Domain for user emails")
		batchFile              = flag.String("batch-file", "email_security_groups_batch.json", "Path for email security group batch file")
		scriptFile             = flag.String("script-file", "add_users_to_email_groups.ps1", "Path for PowerShell script file")
		welcomeEmailBatchFile  = flag.String("welcome-email-batch", "welcome_emails_batch.json", "Path for welcome email batch file")
		welcomeEmailScriptFile = flag.String("welcome-email-script", "send_welcome_emails.ps1", "Path for welcome email PowerShell script file")
		generateWelcomeEmails  = flag.Bool("generate-welcome-emails", true, "Generate PowerShell script for welcome emails")
	)
	flag.Parse()

	// Validate required flags
	if *csvFile == "" {
		log.Fatal("CSV file path is required. Use -csv flag.")
	}

	// Initialize flag
	logLevel := logger.LevelInfo
	if *verbose {
		logLevel = logger.LevelDebug
	}

	outputDir := paths.ResolveOutputDir()
	logFile := filepath.Join(outputDir, "hermes.log")

	appLogger, err := logger.NewConsole(logLevel, logFile)
	if err != nil {
		log.Fatal("Failed to initialize logger ", err)
	}
	defer appLogger.Close()

	appLogger.Info("Starting Hermes onboarding application",
		"dry_run", *dryRun,
		"verbose", *verbose,
	)

	// Load configuration
	config := config.LoadConfig()
	appLogger.Info("Configuration loaded successfully")

	// Create Graph client
	client, err := graph.NewClient(config, appLogger)
	if err != nil {
		appLogger.Error("Failed to create Graph client", "error", err)
		log.Fatal("Failed to create Graph client: ", err)
	}

	appLogger.Info("Graph client created successfully")

	// Configure onboarding properly
	onboardingConfig := onboarding.OnboardingConfig{
		CSVFilePath:                  *csvFile,
		GroupMappingsFilePath:        *groupMappings,
		DryRun:                       *dryRun,
		Verbose:                      *verbose,
		Domain:                       *domain,
		EmailSecurityGroupBatchFile:  *batchFile,
		EmailSecurityGroupScriptFile: *scriptFile,
		WelcomeEmailBatchFile:        *welcomeEmailBatchFile,
		WelcomeEmailScriptFile:       *welcomeEmailScriptFile,
	}

	// Validate configuration
	if err := onboarding.ValidateConfig(onboardingConfig); err != nil {
		appLogger.Error("Invalid configuration", "error", err)
		log.Fatal("Invalid configuration: ", err)
	}

	// Run onboarding process
	summary, err := onboarding.Run(client, onboardingConfig, appLogger)
	if err != nil {
		appLogger.Error("Onboarding process failed", "error", err)
		log.Fatal("Onboarding process failed: ", err)
	}

	// Generate email security groups PowerShell script if needed
	if !onboardingConfig.DryRun && summary.UsersWithEmailSecurityGroups > 0 {
		if err := processEmailSecurityGroups(summary, appLogger); err != nil {
			appLogger.Error("Failed to process email security groups", "error", err)
		}
	}

	// Generate welcome emails PowerShell script if needed
	if *generateWelcomeEmails && !onboardingConfig.DryRun {
		if err := generateWelcomeEmailScript(summary, *welcomeEmailBatchFile, *welcomeEmailScriptFile, appLogger); err != nil {
			appLogger.Error("Failed to generate welcome email script", "error", err)
		}
	}

	// Handle results
	if summary.FailureCount > 0 {
		appLogger.Error("Onboarding completed with some failures",
			"failure_count", summary.FailureCount,
			"success_count", summary.SuccessCount)

		// Write failed users to a separate file for retry
		if err := writeFailedUsers(summary, "failed_users.log", appLogger); err != nil {
			appLogger.Error("Failed to write failed users log", "error", err)
		}
	} else {
		writeFailedUsers(summary, "failed_users.log", appLogger)
	}

	appLogger.Info("Onboarding process completed successfully",
		"total_users", summary.TotalUsers,
		"success_count", summary.SuccessCount,
		"failure_count", summary.FailureCount,
	)

	// If not a dry run and there were email security groups, remind about PowerShell script
	if !onboardingConfig.DryRun {
		if summary.UsersWithEmailSecurityGroups > 0 {
			appLogger.Info("🚨 ACTION REQUIRED: Email-enabled security groups need PowerShell script execution")
			appLogger.Info("PowerShell script details",
				"script_file", summary.EmailSecurityGroupScriptFile,
				"affected_users", summary.UsersWithEmailSecurityGroups,
			)
			appLogger.Info("To complete setup:")
			appLogger.Info("  1. Open PowerShell as Administrator")
			appLogger.Info("  2. Ensure Exchange Online PowerShell module is installed:")
			appLogger.Info("     Install-Module -Name ExchangeOnlineManagement")
			appLogger.Info("  3. Run the script:")
			appLogger.Info("     .\\'" + summary.EmailSecurityGroupScriptFile + "'")
		}

		if *generateWelcomeEmails && summary.TotalUsers > 0 {
			appLogger.Info("📧 WELCOME EMAILS: PowerShell script generated")
			appLogger.Info("Welcome email script details",
				"script_file", *welcomeEmailScriptFile,
				"total_users", summary.TotalUsers)
			appLogger.Info("To send welcome emails:")
			appLogger.Info("  1. Open PowerShell as Administrator")
			appLogger.Info("  2. Ensure Microsoft Graph PowerShell module is installed:")
			appLogger.Info("     Install-Module -Name Microsoft.Graph")
			appLogger.Info("  3. Run the script:")
			appLogger.Info("     .\\'" + *welcomeEmailScriptFile + "'")
			appLogger.Info("  4. Or run in test mode first:")
			appLogger.Info("     .\\'" + *welcomeEmailScriptFile + "' -WhatIf")
		}
	}
}

// writeFailedUsers writes failed user information to a log file for manual review
func writeFailedUsers(summary *onboarding.OnboardingSummary, filename string, appLogger *logger.Logger) error {
	outputDir := paths.ResolveOutputDir()

	file, err := os.Create(filepath.Join(outputDir, filename))
	if err != nil {
		return err
	}
	defer file.Close()

	if summary.FailureCount == 0 {
		file.WriteString("No failed users to log.\n")
		appLogger.Debug("No failed users to write to log file")
		return nil
	}

	appLogger.Info("Writing failed users to log file",
		"filename", filename,
		"failure_count", summary.FailureCount,
	)

	file.WriteString("Failed Users Log\n")
	file.WriteString("================\n\n")

	for _, result := range summary.Results {
		if !result.Success {
			file.WriteString("User: " + result.User.Name + "\n")
			file.WriteString("Username: " + result.User.Username + "\n")
			file.WriteString("Position: " + result.User.Position + "\n")
			file.WriteString("Email: " + result.User.Email + "\n")
			if result.Error != nil {
				file.WriteString("Error: " + result.Error.Error() + "\n")
			}
			file.WriteString("Actions attempted:\n")
			for _, action := range result.Actions {
				file.WriteString("  - " + action + "\n")
			}
			file.WriteString("\n---\n\n")
		}
	}

	return nil
}

// Heleper function to generate welcome email script
// This function creates a PowerShell script to send welcome emails to users
func generateWelcomeEmailScript(summary *onboarding.OnboardingSummary, batchFile, scriptFile string, appLogger *logger.Logger) error {
	appLogger.Info("Generating welcome email script",
		"batch_file", batchFile,
		"script_file", scriptFile,
	)

	// Create welcome email handler
	handler := email.NewWelcomeEmailHandler(batchFile)

	// Add all successfully onboarded users
	successCount := 0
	for _, result := range summary.Results {
		if result.Success {
			// Use the actual password that was stored during onboarding
			password := result.TempPassword
			if password == "" {
				// Fallback to checking User.Password field
				password = result.User.Password
				if password == "" {
					// Final fallback - this shouldn't happen with the new implementation
					password = "TempPassword123!"
					appLogger.Warn("No password found for user, using fallback",
						"user", result.User.Name,
						"username", result.User.Username,
					)
				}
			}

			handler.AddWelcomeEmailAssignment(
				result.User.Username,
				result.User.Name,
				result.User.Username+"@smint.no",
				result.User.Email,
				password, // Use the actual password
				EMAILDOMAIN,
			)

			successCount++
		}
	}

	// Save batch file
	if err := handler.SaveWelcomeEmailBatch(EMAILDOMAIN); err != nil {
		return fmt.Errorf("failed to save welcome email batch: %w", err)
	}

	// Generate PowerShell script
	if err := handler.GenerateWelcomeEmailPowerShellScript(scriptFile, EMAILDOMAIN); err != nil {
		return fmt.Errorf("failed to generate welcome email script: %w", err)
	}

	appLogger.Info("Welcome email script generated successfully",
		"users_count", successCount,
		"script_file", scriptFile,
	)

	return nil
}

// processEmailSecurityGroups generates the PowerShell script to add users to email-enabled security groups
func processEmailSecurityGroups(summary *onboarding.OnboardingSummary, appLogger *logger.Logger) error {
	appLogger.Info("Processing email security groups",
		"batch_file", summary.EmailSecurityGroupBatchFile,
	)

	// Load the batch file
	batch, err := groups.LoadEmailSecurityGroupBatch(summary.EmailSecurityGroupBatchFile, appLogger)
	if err != nil {
		return fmt.Errorf("failed to load email security group batch file: %w", err)
	}

	// Create handler and generate script
	handler := groups.NewEmailSecurityGroupHandler(summary.EmailSecurityGroupBatchFile)
	for _, assignment := range batch.Assignments {
		handler.AddAssignment(assignment)
	}

	if err := handler.GeneratePowerShellScript(summary.EmailSecurityGroupScriptFile, appLogger); err != nil {
		return fmt.Errorf("failed to generate email security groups PowerShell script: %w", err)
	}

	appLogger.Info("Email security groups PowerShell script generated successfully",
		"script_file", summary.EmailSecurityGroupScriptFile,
		"total_users", handler.GetTotalUsers(),
	)

	return nil
}

// Example of how to run just the validation
func validateOnly() {
	csvFile := "users.csv"
	groupMappings := "group_mappings.json"

	// Initialize logger for validation
	appLogger, err := logger.NewConsole(logger.LevelDebug, "validation.log")
	if err != nil {
		log.Fatal("Failed to create logger: ", err)
	}
	defer appLogger.Close()

	// Load configuration
	config := config.LoadConfig()

	// Create Graph client
	client, err := graph.NewClient(config, appLogger)
	if err != nil {
		log.Fatal("Failed to create Graph client: ", err)
	}

	// Configure for dry-run validation only
	onboardingConfig := onboarding.OnboardingConfig{
		CSVFilePath:           csvFile,
		GroupMappingsFilePath: groupMappings,
		DryRun:                true,
		Verbose:               true,
		SendWelcomeEmails:     false,
	}

	// Run validation
	summary, err := onboarding.Run(client, onboardingConfig, appLogger)
	if err != nil {
		log.Fatal("Validation failed: ", err)
	}

	appLogger.Info("Validation completed successfully",
		"total_users", summary.TotalUsers,
		"users_with_email_security_groups", summary.UsersWithEmailSecurityGroups,
	)
}

// Example of how to process only email security groups if you have a batch file
func processEmailSecurityGroupsOnly() {
	batchFile := "email_security_groups_batch.json"
	scriptFile := "add_users_to_email_groups.ps1"

	// Initialize logger
	appLogger, err := logger.NewConsole(logger.LevelInfo, "email_security_groups.json")
	if err != nil {
		log.Fatal("Failed to create logger: ", err)
	}
	defer appLogger.Close()

	// Load the batch file
	batch, err := groups.LoadEmailSecurityGroupBatch(batchFile, appLogger)
	if err != nil {
		log.Fatal("Failed to load batch file: ", err)
	}

	appLogger.Info("Processing email security group assignments",
		"assignments_count", len(batch.Assignments),
	)

	// Create handler and regenerate script
	handler := groups.NewEmailSecurityGroupHandler(batchFile)
	for _, assignment := range batch.Assignments {
		handler.AddAssignment(assignment)
	}

	if err := handler.GeneratePowerShellScript(scriptFile, appLogger); err != nil {
		log.Fatal("Failed to generate PowerShell script: ", err)
	}

	appLogger.Info("PowerShell script regenerated successfully",
		"script_file", scriptFile,
	)
}
