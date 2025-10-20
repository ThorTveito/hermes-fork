package onboarding

import (
	"fmt"
	"strings"

	"github.com/bentduso/hermes/internal/csv"
	"github.com/bentduso/hermes/internal/graph"
	"github.com/bentduso/hermes/internal/groups"
	"github.com/bentduso/hermes/pkg/email"
	"github.com/bentduso/hermes/pkg/logger"
	msgraphsdk "github.com/microsoftgraph/msgraph-sdk-go"
)

// OnboardingConfig holds configuration for the onboarding process
type OnboardingConfig struct {
	CSVFilePath           string
	GroupMappingsFilePath string
	SendWelcomeEmails     bool
	DryRun                bool // If true, only log what would be done without actually doing it
	Verbose               bool // If true, provide detailed logging
	// Email-enabled security group configuration
	EmailSecurityGroupBatchFile  string // Path for the batch JSON file
	EmailSecurityGroupScriptFile string // Path for the PowerShell script
	Domain                       string // Domain for user emails (e.g. "smint.no")

	WelcomeEmailBatchFile  string // Path for the welcome email batch JSON file
	WelcomeEmailScriptFile string // Path for the welcome email PowerShell script
}

// OnboardingResult represents the result of processing a single user
type OnboardingResult struct {
	User                csv.Applicant
	UserID              string
	Success             bool
	Error               error
	GroupCount          int
	Groups              []groups.GroupInfo // Groups that would be assigned
	RegularGroups       []groups.GroupInfo // Regular groups processed via Graph API
	EmailSecurityGroups []groups.GroupInfo // Email-enabled security groups for PowerShell
	Actions             []string           // List of actions that were/would be taken
	TempPassword        string             // Actual password used for the user
}

// OnboardingSummary represents the overall results of the onboarding process
type OnboardingSummary struct {
	TotalUsers                   int
	SuccessCount                 int
	FailureCount                 int
	Results                      []OnboardingResult
	Errors                       []string
	DryRun                       bool
	TotalEmailSecurityGroups     int
	EmailSecurityGroupBatchFile  string
	EmailSecurityGroupScriptFile string
	UsersWithEmailSecurityGroups int
	WelcomeEmailBatchFile        string
	WelcomeEmailScriptFile       string
	UsersWithWelcomeEmails       int // Count of users who received welcome emails
}

// Run executes the complete onboarding process with email-enabled security group support
func Run(client *msgraphsdk.GraphServiceClient, config OnboardingConfig, appLogger *logger.Logger) (*OnboardingSummary, error) {
	// Set default values if not provided
	if config.EmailSecurityGroupBatchFile == "" {
		config.EmailSecurityGroupBatchFile = "email_security_groups_batch.json"
	}
	if config.EmailSecurityGroupScriptFile == "" {
		config.EmailSecurityGroupScriptFile = "add_users_to_email_groups.ps1"
	}
	if config.Domain == "" {
		config.Domain = "smint.no"
	}

	if config.DryRun {
		appLogger.Info("=== STARTING DRY-RUN ONBOARDING PROCESS ===")
		appLogger.Warn("No actual changes will be made to Azure AD")
	} else {
		appLogger.Info("=== STARTING ONBOARDING PROCESS ===")
	}

	summary := &OnboardingSummary{
		Results:                      make([]OnboardingResult, 0),
		Errors:                       make([]string, 0),
		DryRun:                       config.DryRun,
		EmailSecurityGroupBatchFile:  config.EmailSecurityGroupBatchFile,
		EmailSecurityGroupScriptFile: config.EmailSecurityGroupScriptFile,
	}

	// Step 1: Validate group mappings
	appLogger.Debug("Starting group mappings validation")

	if err := validateGroupMappings(client, config.GroupMappingsFilePath, config.DryRun, appLogger); err != nil {
		appLogger.Error("Group validation failed", "error", err)
		return summary, fmt.Errorf("group validation failed: %w", err)
	}

	// Step 2: Parse CSV file
	appLogger.Debug("Parsing CSV file", "csv_file", config.CSVFilePath)

	users, err := csv.Parse(config.CSVFilePath)
	if err != nil {
		appLogger.Error("Failed to parse CSV file",
			"csv_file", config.CSVFilePath,
			"error", err,
		)

		return summary, fmt.Errorf("failed to parse CSV: %w", err)
	}

	// Step 3: Filter accepted users
	acceptedUsers := csv.FilterAccepted(users)
	summary.TotalUsers = len(acceptedUsers)

	appLogger.Info("CSV processing completed",
		"total_applicants", len(users),
		"accepted_users", len(acceptedUsers),
	)

	if len(acceptedUsers) == 0 {
		appLogger.Warn("No accepted users found in CSV file")
		return summary, nil
	}

	// Step 4: Pre-load group mappings
	appLogger.Debug("Loading group mappings", "mappings_file", config.GroupMappingsFilePath)
	groupMappings, err := groups.LoadGroupMappings(config.GroupMappingsFilePath, appLogger)
	if err != nil {
		appLogger.Error("Failed to load group mappings", "error", err)

		return summary, fmt.Errorf("failed to load group mappings: %w", err)
	}

	// Step 5: Initialize email security group handler
	var emailHandler *groups.EmailSecurityGroupHandler
	if !config.DryRun {
		emailHandler = groups.NewEmailSecurityGroupHandler(config.EmailSecurityGroupBatchFile)

		appLogger.Debug("Initialized email security group handler")
	}

	// Step 6: Initialize welcome email handler (if sending welcome emails)
	var welcomeEmailHandler *email.WelcomeEmailHandler
	if config.SendWelcomeEmails && !config.DryRun {
		welcomeEmailHandler = email.NewWelcomeEmailHandler(config.WelcomeEmailBatchFile)

		appLogger.Debug("Initialized welcome email handler")
	}

	// Step 7: Process each user
	appLogger.Info("Starting user processing", "total_users", len(acceptedUsers))
	for i, user := range acceptedUsers {
		appLogger.Debug("Processing user",
			"index", i+1,
			"total", len(acceptedUsers),
			"name", user.Name,
			"username", user.Username,
			"position", user.Position,
		)

		result := processUserWithEmailSecurity(client, user, config, groupMappings, emailHandler, welcomeEmailHandler, appLogger)
		summary.Results = append(summary.Results, result)

		if result.Success {
			summary.SuccessCount++
			if config.DryRun {
				appLogger.Info("DRY-RUN: Would successfully onboard user",
					"name", user.Name,
					"username", user.Username,
					"position", user.Position,
				)
			} else {
				appLogger.Info("Successfully onboarded user",
					"name", user.Name,
					"username", user.Username,
					"user_id", result.UserID,
					"regular_groups", len(result.RegularGroups),
					"email_security_groups", len(result.EmailSecurityGroups),
				)
			}
		} else {
			summary.FailureCount++

			appLogger.Error("Failed to onboard user",
				"name", user.Name,
				"username", user.Username,
				"error", result.Error,
			)

			summary.Errors = append(summary.Errors, fmt.Sprintf("%s: %v", user.Name, result.Error))
		}

		// Track email security group statistics
		if len(result.EmailSecurityGroups) > 0 {
			summary.UsersWithEmailSecurityGroups++
		}

		// Log detailed actions for this user
		if config.Verbose && len(result.Actions) > 0 {
			appLogger.Debug("User processing actions",
				"user", user.Name,
				"actions", result.Actions,
			)
		}
	}

	// Step 8: Process email-enabled security groups
	if config.DryRun && emailHandler != nil {
		if err := processEmailSecurityGroups(emailHandler, config, appLogger); err != nil {
			appLogger.Error("Failed to process email security groups", "error", err)
			// Don't fail the entire process, but log the error
		}
	} else if config.DryRun {
		// Count total email security group assignments for dry run summary
		for _, result := range summary.Results {
			summary.TotalEmailSecurityGroups += len(result.EmailSecurityGroups)
		}
	}

	// Step 9: Process welcome emails
	if config.SendWelcomeEmails && welcomeEmailHandler != nil {
		if err := processWelcomeEmails(welcomeEmailHandler, config, appLogger); err != nil {
			appLogger.Error("Failed to process welcome emails", "error", err)
			// Don't fail the entire process, but log the error
		}
	} else if config.DryRun && config.SendWelcomeEmails {
		// Count users that would receive welcome emails
		summary.UsersWithWelcomeEmails = summary.SuccessCount
	}

	// Step 10: Log final summary
	logFinalSummary(summary, config.DryRun, appLogger)

	return summary, nil
}

// processUserWithEmailSecurity handles the complete onboarding process for a single user with email security group support
func processUserWithEmailSecurity(
	client *msgraphsdk.GraphServiceClient,
	user csv.Applicant,
	config OnboardingConfig,
	groupMappings *groups.GroupMappings,
	emailHandler *groups.EmailSecurityGroupHandler,
	welcomeEmailHandler *email.WelcomeEmailHandler,
	appLogger *logger.Logger,
) OnboardingResult {
	result := OnboardingResult{
		User:    user,
		Success: false,
		Actions: make([]string, 0),
	}

	// Determine which groups this user should be assigned to
	allGroups := groupMappings.GetGroupsForPosition(user.Position, appLogger)
	result.Groups = allGroups
	result.GroupCount = len(allGroups)

	// Separate groups by type
	for _, group := range allGroups {
		if strings.ToLower(group.Type) == "mail enabled security" {
			result.EmailSecurityGroups = append(result.EmailSecurityGroups, group)
		} else {
			result.RegularGroups = append(result.RegularGroups, group)
		}
	}

	appLogger.Debug("User group assignment analysis",
		"user", user.Name,
		"username", user.Username,
		"position", user.Position,
		"total_groups", len(allGroups),
		"regular_groups", len(result.RegularGroups),
		"email_security_groups", len(result.EmailSecurityGroups),
	)

	if config.DryRun {
		return processDryRunUserWithEmailSecurity(user, result, config, appLogger)
	}

	return processRealUserWithEmailSecurity(client, user, result, config, groupMappings, emailHandler, welcomeEmailHandler, appLogger)
}

// processDryRunUserWithEmailSecurity handles dry-run processing for a user with email security group details
func processDryRunUserWithEmailSecurity(user csv.Applicant, result OnboardingResult, config OnboardingConfig, appLogger *logger.Logger) OnboardingResult {
	result.UserID = fmt.Sprintf("dry-run-user-id-%s", user.Username)

	appLogger.Debug("Processing user in dry-run mode",
		"name", user.Name,
		"username", user.Username,
		"position", user.Position,
	)

	// Log what would be done
	result.Actions = append(result.Actions, fmt.Sprintf("Create user: %s", user.Name))
	result.Actions = append(result.Actions, fmt.Sprintf("Set username: %s", user.Username))
	result.Actions = append(result.Actions, fmt.Sprintf("Set UPN: %s@%s", user.Username, config.Domain))
	result.Actions = append(result.Actions, fmt.Sprintf("Set mail: %s@studentmediene.no", user.Username))
	result.Actions = append(result.Actions, fmt.Sprintf("Set phone: %s", user.PhoneNumber))
	result.Actions = append(result.Actions, fmt.Sprintf("Set display name: %s", user.Name))
	result.Actions = append(result.Actions, "Set temporary password: TempPassword123!")
	result.Actions = append(result.Actions, "Force password change on first login: true")
	result.Actions = append(result.Actions, "Account enabled: true")

	// Log regular group assignments
	if len(result.RegularGroups) > 0 {
		result.Actions = append(result.Actions, fmt.Sprintf("Add to %d regular groups via Graph API:", len(result.RegularGroups)))
		for _, group := range result.RegularGroups {
			result.Actions = append(result.Actions, fmt.Sprintf("  - %s (%s) [%s]", group.Name, group.ID, group.Type))
		}
	}

	// Log email security group assignments
	if len(result.EmailSecurityGroups) > 0 {
		result.Actions = append(result.Actions, fmt.Sprintf("Queue for %d email-enabled security groups (PowerShell script):", len(result.EmailSecurityGroups)))
		for _, group := range result.EmailSecurityGroups {
			result.Actions = append(result.Actions, fmt.Sprintf("  - %s (%s) [%s]", group.Name, group.ID, group.Type))
		}
	}

	// Log email sending
	if config.SendWelcomeEmails {
		result.Actions = append(result.Actions, fmt.Sprintf("Send welcome email to: %s", user.Email))
	}

	appLogger.Info("DRY-RUN: User processing simulation completed",
		"name", user.Name,
		"username", user.Username,
		"regular_groups", len(result.RegularGroups),
		"email_security_groups", len(result.EmailSecurityGroups),
		"would_send_welcome_email", config.SendWelcomeEmails,
	)

	result.Success = true
	return result
}

// processRealUserWithEmailSecurity handles actual processing for a user with email security group support
func processRealUserWithEmailSecurity(
	client *msgraphsdk.GraphServiceClient,
	user csv.Applicant,
	result OnboardingResult,
	config OnboardingConfig,
	groupMappings *groups.GroupMappings,
	emailHandler *groups.EmailSecurityGroupHandler,
	welcomeEmailHandler *email.WelcomeEmailHandler,
	appLogger *logger.Logger,
) OnboardingResult {
	// Step 1: Create user in Azure AD
	appLogger.Debug("Creating user in Azure AD",
		"name", user.Name,
		"username", user.Username,
	)

	createdUser, tempPassword, err := graph.CreateUser(client, user, appLogger)
	if err != nil {
		appLogger.Error("Failed to create user in Azure AD",
			"name", user.Name,
			"username", user.Username,
			"error", err,
		)

		result.Error = fmt.Errorf("failed to create user: %w", err)
		return result
	}

	result.UserID = *createdUser.GetId()
	result.Actions = append(result.Actions, fmt.Sprintf("Created user with ID: %s", result.UserID))

	// Store the actual password used for the user in the result
	result.TempPassword = tempPassword
	// Also store it in the User struct for backward compatibility
	result.User.Password = tempPassword

	appLogger.Info("User created successfully in Azure AD",
		"name", user.Name,
		"username", user.Username,
		"user_id", result.UserID,
		"upn", *createdUser.GetUserPrincipalName(),
	)

	// Step 2: Process group assignments with email security group separation
	userEmail := fmt.Sprintf("%s@%s", user.Username, config.Domain)

	appLogger.Debug("Processing group assignments",
		"user_id", result.UserID,
		"total_groups", len(result.Groups),
		"regular_groups", len(result.RegularGroups),
		"email_security_groups", len(result.EmailSecurityGroups),
	)

	groupAssignmentSuccess := true
	if err := groupMappings.AddUserToEmailSecurityGroups(client, result.UserID, user.Name, userEmail, result.Groups, emailHandler, appLogger); err != nil {
		appLogger.Error("Failed to process group assignments",
			"user_id", result.UserID,
			"user_name", user.Name,
			"error", err,
		)

		groupAssignmentSuccess = false
		result.Error = fmt.Errorf("user created but group assignment failed: %w", err)
		result.Actions = append(result.Actions, fmt.Sprintf("Group assignment failed: %v", err))
	} else {
		if len(result.RegularGroups) > 0 {
			result.Actions = append(result.Actions, fmt.Sprintf("Successfully assigned to %d regular groups", len(result.RegularGroups)))
		}
		if len(result.EmailSecurityGroups) > 0 {
			result.Actions = append(result.Actions, fmt.Sprintf("Queued for %d email-enabled security groups", len(result.EmailSecurityGroups)))
		}
	}

	// Step 3: Handle welcome email with the actual password
	emailSuccess := true
	if config.SendWelcomeEmails && welcomeEmailHandler != nil {
		appLogger.Debug("Queuing welcome email",
			"user_name", user.Name,
			"personal_email", user.Email,
			"work_email", userEmail)

		// Use the actual password that was set for the user
		welcomeEmailHandler.AddWelcomeEmailAssignment(
			user.Username,
			user.Name,
			fmt.Sprintf("%s@%s", user.Username, config.Domain),
			user.Email,
			tempPassword, // Use the actual password from CreateUser
			config.Domain,
		)

		result.Actions = append(result.Actions, fmt.Sprintf("Queued welcome email for: %s", user.Email))

		appLogger.Info("Queued welcome email for user",
			"user_name", user.Name,
			"personal_email", user.Email,
		)
	}

	result.Success = groupAssignmentSuccess && emailSuccess
	return result
}

// processWelcomeEmails handles the batch processing of welcome emails
func processWelcomeEmails(welcomeEmailHandler *email.WelcomeEmailHandler, config OnboardingConfig, appLogger *logger.Logger) error {
	pendingSummary := welcomeEmailHandler.GetPendingAssignmentsSummary()

	if pendingSummary == "No pending welcome email assignments" {
		appLogger.Debug("No welcome email assignments to process")
		return nil
	}

	appLogger.Info("=== PROCESSING WELCOME EMAILS ===")
	appLogger.Debug("Welcome email processing details", "summary", pendingSummary)

	// Save batch file
	if err := welcomeEmailHandler.SaveWelcomeEmailBatch(config.Domain); err != nil {
		appLogger.Error("Failed to save welcome email batch", "error", err)

		return fmt.Errorf("failed to save welcome email batch: %w", err)
	}

	// Generate PowerShell script
	if err := welcomeEmailHandler.GenerateWelcomeEmailPowerShellScript(config.WelcomeEmailScriptFile, config.Domain); err != nil {
		appLogger.Error("Failed to generate welcome email PowerShell script", "error", err)

		return fmt.Errorf("failed to generate welcome email PowerShell script: %w", err)
	}

	appLogger.Info("Welcome email processing completed",
		"batch_file", config.WelcomeEmailBatchFile,
		"script_file", config.WelcomeEmailScriptFile,
	)

	appLogger.Info("IMPORTANT NEXT STEPS:")
	appLogger.Info("1. Run the PowerShell script with appropriate permissions")
	appLogger.Info("2. The script will connect to Microsoft Graph and send welcome emails")
	appLogger.Info("3. Ensure you have the Microsoft.Graph PowerShell module installed")
	appLogger.Info("4. Execute: .\\" + config.WelcomeEmailScriptFile)

	return nil
}

// processEmailSecurityGroups handles the batch processing of email-enabled security groups
func processEmailSecurityGroups(emailHandler *groups.EmailSecurityGroupHandler, config OnboardingConfig, appLogger *logger.Logger) error {
	pendingSummary := emailHandler.GetPendingAssignmentsSummary()

	if pendingSummary == "No pending email-enabled security group assignments" {
		appLogger.Debug("No email-enabled security group assignments to process")

		return nil
	}

	appLogger.Info("=== PROCESSING EMAIL-ENABLED SECURITY GROUPS ===")
	appLogger.Debug("Email security group processing details", "summary", pendingSummary)

	// Save batch file
	if err := emailHandler.SaveBatch(appLogger); err != nil {
		appLogger.Error("Failed to save email security group batch", "error", err)

		return fmt.Errorf("failed to save email security group batch: %w", err)
	}

	// Generate PowerShell script
	if err := emailHandler.GeneratePowerShellScript(config.EmailSecurityGroupScriptFile, appLogger); err != nil {
		appLogger.Error("Failed to generate PowerShell script", "error", err)

		return fmt.Errorf("failed to generate PowerShell script: %w", err)
	}

	appLogger.Info("Email security group processing completed",
		"batch_file", config.EmailSecurityGroupBatchFile,
		"script_file", config.EmailSecurityGroupScriptFile,
	)

	appLogger.Info("IMPORTANT NEXT STEPS:")
	appLogger.Info("1. Run the PowerShell script with Exchange Online administrator permissions")
	appLogger.Info("2. The script will connect to Exchange Online and add users to email-enabled security groups")
	appLogger.Info("3. Ensure you have the Exchange Online PowerShell module installed")
	appLogger.Info("4. Execute: .\\" + config.EmailSecurityGroupScriptFile)

	return nil
}

// validateGroupMappings validates that all groups in the mappings exist, including email security groups
func validateGroupMappings(client *msgraphsdk.GraphServiceClient, mappingsPath string, dryRun bool, appLogger *logger.Logger) error {
	appLogger.Info("Starting group mappings validation",
		"mappings_path", mappingsPath,
		"dry_run", dryRun,
	)

	// Load the mappings first
	mappings, err := groups.LoadGroupMappings(mappingsPath, appLogger)
	if err != nil {
		return fmt.Errorf("failed to load group mappings file: %w", err)
	}

	// Count different types of groups
	totalGroups := len(mappings.DefaultGroups)
	regularGroups := 0
	emailSecurityGroups := 0

	for _, group := range mappings.DefaultGroups {
		if strings.ToLower(group.Type) == "mail enabled security" {
			emailSecurityGroups++
		} else {
			regularGroups++
		}
	}

	for _, mapping := range mappings.Mappings {
		totalGroups += len(mapping.Groups)
		for _, group := range mapping.Groups {
			if strings.ToLower(group.Type) == "mail enabled security" {
				emailSecurityGroups++
			} else {
				regularGroups++
			}
		}
	}

	appLogger.Info("Group mappings analysis",
		"total_groups", totalGroups,
		"regular_groups", regularGroups,
		"email_security_groups", emailSecurityGroups,
	)

	if dryRun {
		appLogger.Info("Performing dry-run validation checks")

		// Validate regular groups via Graph API (read-only)
		if regularGroups > 0 {
			appLogger.Debug("Validating regular groups via Graph API",
				"count", regularGroups,
			)

			if err := groups.ValidateGroupMappings(client, mappings, appLogger); err != nil {
				appLogger.Error("Regular group validation failed in dry-run", "error", err)

				return fmt.Errorf("regular group validation failed: %w", err)
			}

			appLogger.Info("Regular groups validation successful")
		}

		// Validate email-enabled security groups
		if emailSecurityGroups > 0 {
			appLogger.Debug("Validating email-enabled security groups",
				"count", emailSecurityGroups,
			)

			// Try Graph API validation first
			if err := groups.ValidateAllEmailSecurityGroups(client, mappings, appLogger); err != nil {
				appLogger.Warn("Email security group validation via Graph API failed", "error", err)

				// Generate PowerShell validation script as fallback
				appLogger.Info("Generating PowerShell validation script as fallback")

				validationScript := "validate_email_security_groups.ps1"
				if err := groups.GenerateEmailSecurityGroupValidationScript(mappings, validationScript, appLogger); err != nil {
					appLogger.Error("Failed to generate validation script", "error", err)
				} else {
					appLogger.Info("Generated validation script",
						"script_file", validationScript,
					)
					appLogger.Info("RECOMMENDATION: Run the validation script before proceeding with actual onboarding")
				}

				// Don't fail the dry run, but warn
				appLogger.Warn("Email security group validation failed - PowerShell script may encounter errors")
			} else {
				appLogger.Info("Email-enabled security groups validation successful")
			}
		}

		return nil
	}

	// For non-dry runs, perform full validation
	appLogger.Info("Performing full group validation")

	// Validate regular groups
	if regularGroups > 0 {
		if err := graph.ValidateGroupAccess(client, mappingsPath, appLogger); err != nil {
			appLogger.Error("Regular group validation failed", "error", err)

			return fmt.Errorf("regular group validation failed: %w", err)
		}

		appLogger.Info("Regular groups validation successful")
	}

	// Validate email-enabled security groups
	if emailSecurityGroups > 0 {
		if err := groups.ValidateAllEmailSecurityGroups(client, mappings, appLogger); err != nil {
			appLogger.Error("Email security group validation failed", "error", err)

			// Generate validation script for manual verification
			appLogger.Info("Generating PowerShell validation script for manual verification")

			validationScript := "validate_email_security_groups.ps1"
			if scriptErr := groups.GenerateEmailSecurityGroupValidationScript(mappings, validationScript, appLogger); scriptErr != nil {
				appLogger.Error("Failed to generate validation script", "error", scriptErr)
			} else {
				appLogger.Info("Generated validation script for manual verification",
					"script_file", validationScript,
				)
			}

			return fmt.Errorf("email security group validation failed: %w", err)
		}

		appLogger.Info("Email-enabled security groups validation successful")
	}

	appLogger.Info("All group validation completed successfully")

	return nil
}

// logFinalSummary logs a comprehensive summary of the onboarding process
func logFinalSummary(summary *OnboardingSummary, dryRun bool, appLogger *logger.Logger) {
	if dryRun {
		appLogger.Info("=== DRY-RUN ONBOARDING SUMMARY ===")
	} else {
		appLogger.Info("=== ONBOARDING SUMMARY ===")
	}

	appLogger.Info("Onboarding process completed",
		"total_users", summary.TotalUsers,
		"successful", summary.SuccessCount,
		"failed", summary.FailureCount,
		"dry_run", dryRun)

	if summary.FailureCount > 0 {
		appLogger.Error("Failed users detected",
			"failure_count", summary.FailureCount,
			"errors", summary.Errors,
		)
	}

	// Group assignment statistics
	if len(summary.Results) > 0 {
		totalGroups := 0
		totalRegularGroups := 0
		totalEmailSecurityGroups := 0

		for _, result := range summary.Results {
			totalGroups += result.GroupCount
			totalRegularGroups += len(result.RegularGroups)
			totalEmailSecurityGroups += len(result.EmailSecurityGroups)
		}

		avgGroups := float64(totalGroups) / float64(len(summary.Results))
		appLogger.Info("Group assignment statistics",
			"average_groups_per_user", fmt.Sprintf("%.1f", avgGroups),
			"regular_groups_processed", totalRegularGroups,
			"email_security_groups_queued", totalEmailSecurityGroups,
			"users_with_email_security_groups", summary.UsersWithEmailSecurityGroups,
		)

		if !dryRun && totalEmailSecurityGroups > 0 {
			appLogger.Info("Email-enabled security groups information",
				"batch_file", summary.EmailSecurityGroupBatchFile,
				"powershell_script", summary.EmailSecurityGroupScriptFile,
				"reminder", "Run the PowerShell script to complete setup",
			)
		}
	}

	if dryRun {
		appLogger.Info("=== END DRY-RUN SUMMARY ===")
		appLogger.Info("No actual changes were made to Azure AD")

		if summary.TotalEmailSecurityGroups > 0 {
			appLogger.Info("Would generate PowerShell script for email security group assignments",
				"assignments_count", summary.TotalEmailSecurityGroups,
			)
		}
	} else {
		appLogger.Info("=== END SUMMARY ===")
	}
}

// ValidateConfig validates the onboarding configuration
func ValidateConfig(config OnboardingConfig) error {
	if config.CSVFilePath == "" {
		return fmt.Errorf("CSV file path is required")
	}

	if config.GroupMappingsFilePath == "" {
		return fmt.Errorf("group mappings file path is required")
	}

	return nil
}
