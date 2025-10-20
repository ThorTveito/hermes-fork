package groups

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/bentduso/hermes/pkg/logger"
	"github.com/bentduso/hermes/pkg/paths"
	msgraphsdk "github.com/microsoftgraph/msgraph-sdk-go"
	"github.com/microsoftgraph/msgraph-sdk-go/models"
)

// GroupInfo represents a single group or distribution list
type GroupInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"` // "security" or "distribution"
}

// KeywordMapping represents the mapping for a specific keyword
type KeywordMapping struct {
	Description string      `json:"description"`
	Groups      []GroupInfo `json:"groups"`
}

// GroupMappings represents the entire configuration structure
type GroupMappings struct {
	Mappings      map[string]KeywordMapping `json:"mappings"`
	DefaultGroups []GroupInfo               `json:"default_groups"`
}

// EmailSecurityGroupAssignment represents a user-to-group assignment for email-enabled security groups
type EmailSecurityGroupAssignment struct {
	UserID    string    `json:"user_id"`
	UserEmail string    `json:"user_email"`
	UserName  string    `json:"user_name"`
	GroupID   string    `json:"group_id"`
	GroupName string    `json:"group_name"`
	Timestamp time.Time `json:"timestamp"`
}

// EmailSecurityGroupBatch contains all pending assignments for email-enabled security groups
type EmailSecurityGroupBatch struct {
	Assignments []EmailSecurityGroupAssignment `json:"assignments"`
	CreatedAt   time.Time                      `json:"created_at"`
	TotalUsers  int                            `json:"total_users"`
	TotalGroups int                            `json:"total_groups"`
}

// EmailSecurityGroupHandler manages email-enabled security group operations
type EmailSecurityGroupHandler struct {
	batchFile   string
	assignments []EmailSecurityGroupAssignment
}

// NewEmailSecurityGroupHandler creates a new handler instance
func NewEmailSecurityGroupHandler(batchFile string) *EmailSecurityGroupHandler {
	return &EmailSecurityGroupHandler{
		batchFile:   batchFile,
		assignments: make([]EmailSecurityGroupAssignment, 0),
	}
}

// AddUserToEmailSecurityGroups processes group assignments, separating email-enabled security groups
func (gm *GroupMappings) AddUserToEmailSecurityGroups(
	client *msgraphsdk.GraphServiceClient,
	userID, userName, userEmail string,
	groups []GroupInfo,
	handler *EmailSecurityGroupHandler,
	appLogger *logger.Logger,
) error {
	appLogger.Debug("Processing user group assignments with email security separation",
		"user_id", userID,
		"user_name", userName,
		"user_email", userEmail,
		"total_groups", len(groups),
	)

	var graphGroups []GroupInfo
	var emailSecurityGroups []GroupInfo

	// Separate groups by type
	for _, group := range groups {
		if strings.ToLower(group.Type) == "mail enabled security" {
			emailSecurityGroups = append(emailSecurityGroups, group)
		} else {
			graphGroups = append(graphGroups, group)
		}
	}

	appLogger.Debug("Separated groups by type",
		"graph_groups", len(graphGroups),
		"email_security_groups", len(emailSecurityGroups),
	)

	var errors []string

	// Process regular groups through Graph API
	if len(graphGroups) > 0 {
		appLogger.Debug("Processing regular groups via Graph API",
			"user_id", userID,
			"groups_count", len(graphGroups),
		)

		if err := AddUserToGroups(client, userID, graphGroups, appLogger); err != nil {
			errors = append(errors, fmt.Sprintf("Graph API groups failed: %v", err))
		} else {
			appLogger.Info("Successfully added user to Graph API groups",
				"user_name", userName,
				"groups_count", len(graphGroups),
			)
		}
	}

	// Collect email-enabled security group assignments for later processing
	if len(emailSecurityGroups) > 0 {
		appLogger.Debug("Queuing email-enabled security groups for PowerShell processing",
			"user_id", userID,
			"groups_count", len(emailSecurityGroups),
		)

		for _, group := range emailSecurityGroups {
			assignment := EmailSecurityGroupAssignment{
				UserID:    userID,
				UserEmail: userEmail,
				UserName:  userName,
				GroupID:   group.ID,
				GroupName: group.Name,
				Timestamp: time.Now(),
			}
			handler.AddAssignment(assignment)
		}

		appLogger.Info("Queued user for email-enabled security groups",
			"user_name", userName,
			"groups_count", len(emailSecurityGroups),
		)
	}

	if len(errors) > 0 {
		appLogger.Error("Group assignment completed with partial failures",
			"user_id", userID,
			"errors", errors,
		)

		return fmt.Errorf("partial failure: %s", strings.Join(errors, "; "))
	}

	return nil
}

// AddAssignment adds a new assignment to the handler
func (h *EmailSecurityGroupHandler) AddAssignment(assignment EmailSecurityGroupAssignment) {
	h.assignments = append(h.assignments, assignment)
}

// SaveBatch saves all collected assignments to a JSON file
func (h *EmailSecurityGroupHandler) SaveBatch(appLogger *logger.Logger) error {
	if len(h.assignments) == 0 {
		if appLogger != nil {
			appLogger.Debug("No email-enabled security group assignments to save")
		}

		return nil
	}

	if appLogger != nil {
		appLogger.Debug("Saving email security group batch",
			"assignments_count", len(h.assignments))
	}

	// Create batch with metadata
	batch := EmailSecurityGroupBatch{
		Assignments: h.assignments,
		CreatedAt:   time.Now(),
		TotalUsers:  h.GetTotalUsers(),
		TotalGroups: h.getTotalGroups(),
	}

	// Ensure batch directory exists
	batchDir := filepath.Join("tmp", "batch")
	if err := os.MkdirAll(batchDir, 0755); err != nil {
		if appLogger != nil {
			appLogger.Error("Failed to create batch directory",
				"directory", batchDir,
				"error", err,
			)
		}

		return fmt.Errorf("failed to create batch directory: %w", err)
	}

	// Save to JSON file in tmp/batch directory
	batchPath := filepath.Join(batchDir, filepath.Base(h.batchFile))
	file, err := os.Create(batchPath)
	if err != nil {
		if appLogger != nil {
			appLogger.Error("Failed to create batch file",
				"batch_path", batchPath,
				"error", err,
			)
		}

		return fmt.Errorf("failed to create batch file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(batch); err != nil {
		if appLogger != nil {
			appLogger.Error("Failed to encode batch to JSON",
				"error", err,
			)
		}

		return fmt.Errorf("failed to encode batch: %w", err)
	}

	if appLogger != nil {
		appLogger.Info("Saved email-enabled security group assignments",
			"assignments_count", len(h.assignments),
			"batch_path", batchPath,
		)
	}

	return nil
}

// GeneratePowerShellScript creates a PowerShell script to handle the Exchange Online operations
func (h *EmailSecurityGroupHandler) GeneratePowerShellScript(scriptPath string, appLogger *logger.Logger) error {
	if len(h.assignments) == 0 {
		if appLogger != nil {
			appLogger.Debug("No assignments to generate PowerShell script for")
		}

		return nil
	}

	if appLogger != nil {
		appLogger.Debug("Generating PowerShell script for email security groups",
			"script_path", scriptPath,
			"assignments_count", len(h.assignments),
		)
	}

	script := h.buildPowerShellScript()

	outputDir := paths.ResolveOutputDir()
	fullScriptPath := filepath.Join(outputDir, scriptPath)

	file, err := os.Create(fullScriptPath)
	if err != nil {
		if appLogger != nil {
			appLogger.Error("Failed to create PowerShell script file",
				"script_path", fullScriptPath,
				"error", err,
			)
		}

		return fmt.Errorf("failed to create PowerShell script: %w", err)
	}
	defer file.Close()

	if _, err := file.WriteString(script); err != nil {
		if appLogger != nil {
			appLogger.Error("Failed to write PowerShell script content",
				"error", err,
			)
		}

		return fmt.Errorf("failed to write PowerShell script: %w", err)
	}

	if appLogger != nil {
		appLogger.Info("Generated PowerShell script successfully",
			"script_path", fullScriptPath,
			"assignments_count", len(h.assignments),
		)
	}

	return nil
}

// buildPowerShellScript constructs the PowerShell script content
func (h *EmailSecurityGroupHandler) buildPowerShellScript() string {
	var script strings.Builder

	// Script header
	script.WriteString("# PowerShell script for adding users to email-enabled security groups\n")
	script.WriteString("# Generated by Hermes application\n")
	script.WriteString(fmt.Sprintf("# Created: %s\n", time.Now().Format("2006-01-02 15:04:05")))
	script.WriteString(fmt.Sprintf("# Total assignments: %d\n", len(h.assignments)))
	script.WriteString("# This script requires Exchange Online PowerShell module\n\n")

	// Connection setup
	script.WriteString("# Connect to Exchange Online\n")
	script.WriteString("Write-Host \"Connecting to Exchange Online...\" -ForegroundColor Yellow\n")
	script.WriteString("try {\n")
	script.WriteString("    Connect-ExchangeOnline -ShowBanner:$false\n")
	script.WriteString("    Write-Host \"Successfully connected to Exchange Online\" -ForegroundColor Green\n")
	script.WriteString("} catch {\n")
	script.WriteString("    Write-Error \"Failed to connect to Exchange Online: $_\"\n")
	script.WriteString("    exit 1\n")
	script.WriteString("}\n\n")

	// Initialize counters
	script.WriteString("# Initialize counters\n")
	script.WriteString("$successCount = 0\n")
	script.WriteString("$errorCount = 0\n")
	script.WriteString("$errors = @()\n\n")

	// Process assignments
	script.WriteString("# Process user-to-group assignments\n")
	script.WriteString(fmt.Sprintf("Write-Host \"Processing %d group assignments...\" -ForegroundColor Yellow\n\n", len(h.assignments)))

	// Group assignments by group for better performance
	groupAssignments := h.groupAssignmentsByGroup()

	for groupName, assignments := range groupAssignments {
		script.WriteString(fmt.Sprintf("# Adding users to group: %s\n", groupName))
		script.WriteString(fmt.Sprintf("Write-Host \"Processing group: %s (%d users)\" -ForegroundColor Cyan\n", groupName, len(assignments)))

		for _, assignment := range assignments {
			script.WriteString("try {\n")
			script.WriteString(fmt.Sprintf("    Add-DistributionGroupMember -Identity '%s' -Member '%s' -ErrorAction Stop\n", assignment.GroupID, assignment.UserEmail))
			script.WriteString(fmt.Sprintf("    Write-Host \" Added %s to %s\" -ForegroundColor Green\n", assignment.UserName, groupName))
			script.WriteString("    $successCount++\n")
			script.WriteString("} catch {\n")
			script.WriteString(fmt.Sprintf("    $errorMsg = \"Failed to add %s to %s: $_\"\n", assignment.UserName, groupName))
			script.WriteString("    Write-Host \" $errorMsg\" -ForegroundColor Red\n")
			script.WriteString("    $errors += $errorMsg\n")
			script.WriteString("    $errorCount++\n")
			script.WriteString("}\n\n")
		}
	}

	// Summary and cleanup
	script.WriteString("# Summary\n")
	script.WriteString("Write-Host \"=== SUMMARY ===\" -ForegroundColor Yellow\n")
	script.WriteString("Write-Host \"Successful assignments: $successCount\" -ForegroundColor Green\n")
	script.WriteString("Write-Host \"Failed assignments: $errorCount\" -ForegroundColor $(if($errorCount -gt 0) {'Red'} else {'Green'})\n\n")

	script.WriteString("if ($errorCount -gt 0) {\n")
	script.WriteString("    Write-Host \"Errors encountered:\" -ForegroundColor Red\n")
	script.WriteString("    foreach ($error in $errors) {\n")
	script.WriteString("        Write-Host \"  - $error\" -ForegroundColor Red\n")
	script.WriteString("    }\n")
	script.WriteString("}\n\n")

	script.WriteString("# Disconnect from Exchange Online\n")
	script.WriteString("Write-Host \"Disconnecting from Exchange Online...\" -ForegroundColor Yellow\n")
	script.WriteString("Disconnect-ExchangeOnline -Confirm:$false\n")
	script.WriteString("Write-Host \"Script completed\" -ForegroundColor Green\n")

	return script.String()
}

// groupAssignmentsByGroup groups assignments by group name for better script organization
func (h *EmailSecurityGroupHandler) groupAssignmentsByGroup() map[string][]EmailSecurityGroupAssignment {
	grouped := make(map[string][]EmailSecurityGroupAssignment)

	for _, assignment := range h.assignments {
		grouped[assignment.GroupName] = append(grouped[assignment.GroupName], assignment)
	}

	return grouped
}

// GetTotalUsers returns the number of unique users in assignments
func (h *EmailSecurityGroupHandler) GetTotalUsers() int {
	userSet := make(map[string]bool)
	for _, assignment := range h.assignments {
		userSet[assignment.UserID] = true
	}

	return len(userSet)
}

// getTotalGroups returns the number of unique groups in assignments
func (h *EmailSecurityGroupHandler) getTotalGroups() int {
	groupSet := make(map[string]bool)
	for _, assignment := range h.assignments {
		groupSet[assignment.GroupID] = true
	}

	return len(groupSet)
}

// LoadBatch loads a previously saved batch file
func LoadEmailSecurityGroupBatch(batchFile string, appLogger *logger.Logger) (*EmailSecurityGroupBatch, error) {
	if appLogger != nil {
		appLogger.Debug("Loading email security group batch file",
			"batch_file", batchFile,
		)
	}

	// Try to open the file from the tmp/batch directory first
	batchPath := filepath.Join("tmp", "batch", filepath.Base(batchFile))
	file, err := os.Open(batchPath)
	if err != nil {
		// Fallback to the original path if not found
		file, err = os.Open(batchFile)
		if err != nil {
			if appLogger != nil {
				appLogger.Error("Failed to open batch file",
					"batch_file", batchFile,
					"batch_path", batchPath,
					"error", err,
				)
			}

			return nil, fmt.Errorf("failed to open batch file: %w", err)
		}
	}
	defer file.Close()

	var batch EmailSecurityGroupBatch
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&batch); err != nil {
		if appLogger != nil {
			appLogger.Error("Failed to decode batch file",
				"error", err,
			)
		}

		return nil, fmt.Errorf("failed to decode batch file: %w", err)
	}

	if appLogger != nil {
		appLogger.Info("Successfully loaded email security group batch",
			"assignments_count", len(batch.Assignments),
			"total_users", batch.TotalUsers,
			"total_groups", batch.TotalGroups)
	}

	return &batch, nil
}

// ProcessUserGroupAssignmentWithEmailSecurity handles group assignment including email-enabled security groups
func ProcessUserGroupAssignmentWithEmailSecurity(
	client *msgraphsdk.GraphServiceClient,
	userId, userName, userEmail, position, mappingsFile string,
	emailHandler *EmailSecurityGroupHandler,
	appLogger *logger.Logger,
) error {
	appLogger.Debug("Processing user group assignment with email security support",
		"user_id", userId,
		"user_name", userName,
		"position", position,
		"mappings_file", mappingsFile)

	// Load group mappings
	mappings, err := LoadGroupMappings(mappingsFile, appLogger)
	if err != nil {
		return fmt.Errorf("failed to load group mappings: %w", err)
	}

	// Get groups for the user's position
	groups := mappings.GetGroupsForPosition(position, appLogger)
	if len(groups) == 0 {
		appLogger.Warn("No groups found for position",
			"position", position,
			"user_id", userId,
		)

		return nil
	}

	// Print summary for debugging
	mappings.PrintGroupSummary(position, appLogger)

	// Process groups with email security group handling
	return mappings.AddUserToEmailSecurityGroups(client, userId, userName, userEmail, groups, emailHandler, appLogger)
}

// GetPendingAssignmentsSummary returns a summary of pending assignments
func (h *EmailSecurityGroupHandler) GetPendingAssignmentsSummary() string {
	if len(h.assignments) == 0 {
		return "No pending email-enabled security group assignments"
	}

	return fmt.Sprintf("Pending assignments: %d users across %d groups",
		h.GetTotalUsers(), h.getTotalGroups())
}

// LoadGroupMappings loads the group mappings from a JSON file
func LoadGroupMappings(filename string, appLogger *logger.Logger) (*GroupMappings, error) {
	appLogger.Debug("Loading group mappings from file",
		"filename", filename,
	)

	file, err := os.Open(filename)
	if err != nil {
		appLogger.Error("Failed to open group mappings file",
			"filename", filename,
			"error", err,
		)

		return nil, fmt.Errorf("failed to open group mappings file: %w", err)
	}
	defer file.Close()

	var mappings GroupMappings
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&mappings); err != nil {
		appLogger.Error("Failed to decode group mappings JSON",
			"filename", filename,
			"error", err,
		)

		return nil, fmt.Errorf("failed to decode group mappings JSON: %w", err)
	}

	appLogger.Info("Successfully loaded group mappings",
		"filename", filename,
		"mappings_count", len(mappings.Mappings),
		"default_groups_count", len(mappings.DefaultGroups),
	)

	return &mappings, nil
}

// GetGroupsForPosition determines which groups a user should be added to based on their position
func (gm *GroupMappings) GetGroupsForPosition(position string, appLogger *logger.Logger) []GroupInfo {
	var allGroups []GroupInfo

	// Always add default groups
	allGroups = append(allGroups, gm.DefaultGroups...)

	// Normalize the position string for matching
	positionLower := strings.ToLower(strings.TrimSpace(position))

	appLogger.Debug("Looking for groups for position",
		"position", position,
		"normalized_position", positionLower,
		"default_groups_count", len(gm.DefaultGroups),
	)

	// Check each keyword mapping
	matched := false

	for _, matchType := range []string{"exact", "prefix", "substring"} {
		for keyword, mapping := range gm.Mappings {
			keywordLower := strings.ToLower(keyword)

			switch matchType {
			case "exact":
				if positionLower == keywordLower {
					appLogger.Info("Found exact match for position",
						"position", positionLower,
						"keyword", keywordLower,
						"groups_count", len(mapping.Groups),
					)

					allGroups = append(allGroups, mapping.Groups...)
					matched = true
				}
			case "prefix":
				if strings.HasPrefix(positionLower, keywordLower) {
					appLogger.Info("Found prefix match for position",
						"position", positionLower,
						"keyword", keywordLower,
						"groups_count", len(mapping.Groups),
					)

					allGroups = append(allGroups, mapping.Groups...)
					matched = true
				}
			case "substring":
				if strings.Contains(positionLower, keywordLower) {
					appLogger.Info("Found substring match for position",
						"position", positionLower,
						"keyword", keywordLower,
						"groups_count", len(mapping.Groups),
					)

					allGroups = append(allGroups, mapping.Groups...)
					matched = true
				}
			}
		}

		if matched {
			break // stop after first match type that returns results
		}
	}

	// Remove duplicates based on group ID
	uniqueGroups := removeDuplicateGroups(allGroups)

	if len(uniqueGroups) == 0 {
		appLogger.Warn("No groups found for position, only default groups will be applied",
			"position", position,
		)

		return gm.DefaultGroups
	}

	appLogger.Info("Determined groups for position",
		"position", position,
		"total_groups", len(uniqueGroups),
		"matched", matched,
	)

	return uniqueGroups
}

// AddUserToGroups adds a user to all specified groups
func AddUserToGroups(client *msgraphsdk.GraphServiceClient, userID string, groups []GroupInfo, appLogger *logger.Logger) error {
	appLogger.Debug("Adding user to multiple groups",
		"user_id", userID,
		"groups_count", len(groups),
	)

	var errors []string
	successCount := 0

	for _, group := range groups {
		appLogger.Debug("Processing group assignment",
			"user_id", userID,
			"group_id", group.ID,
			"group_name", group.Name,
			"group_type", group.Type,
		)

		if err := addUserToSingleGroup(client, userID, group, appLogger); err != nil {
			errorMsg := fmt.Sprintf("Failed to add user to group '%s' (%s): %v", group.Name, group.ID, err)

			appLogger.Error("Failed to add user to group",
				"user_id", userID,
				"group_id", group.ID,
				"group_name", group.Name,
				"error", err,
			)

			errors = append(errors, errorMsg)
		} else {
			appLogger.Debug("Successfully added user to group",
				"user_id", userID,
				"group_id", group.ID,
				"group_name", group.Name,
				"group_type", group.Type,
			)

			successCount++
		}
	}

	if len(errors) > 0 {
		appLogger.Error("Group assignment completed with failures",
			"user_id", userID,
			"success_count", successCount,
			"failure_count", len(errors),
			"total_groups", len(groups),
		)

		return fmt.Errorf("failed to add user to %d groups", len(errors))
	}

	appLogger.Info("Successfully added user to all groups",
		"user_id", userID,
		"groups_count", len(groups),
	)

	return nil
}

// addUserToSingleGroup adds a user to a single group
func addUserToSingleGroup(client *msgraphsdk.GraphServiceClient, userID string, group GroupInfo, appLogger *logger.Logger) error {
	// Create directory object reference for the user
	requestBody := models.NewReferenceCreate()
	odataId := fmt.Sprintf("https://graph.microsoft.com/v1.0/directoryObjects/%s", userID)
	requestBody.SetOdataId(&odataId)

	// Add user to the group
	err := client.Groups().ByGroupId(group.ID).Members().Ref().Post(
		context.Background(),
		requestBody,
		nil,
	)

	if err != nil {
		// Check if the error is because user is already in the group
		if strings.Contains(err.Error(), "already exists") || strings.Contains(err.Error(), "already a member") {
			appLogger.Debug("User is already a member of group",
				"user_id", userID,
				"group_name", group.Name,
				"group_id", group.ID,
			)

			return nil
		}

		return err
	}

	return nil
}

// ValidateGroupMappings checks if all groups in the mappings exist in Azure AD
func ValidateGroupMappings(client *msgraphsdk.GraphServiceClient, mappings *GroupMappings, appLogger *logger.Logger) error {
	var allGroups []GroupInfo

	// Collect all groups from mappings and defaults
	allGroups = append(allGroups, mappings.DefaultGroups...)
	for _, mapping := range mappings.Mappings {
		allGroups = append(allGroups, mapping.Groups...)
	}

	// Remove duplicates
	uniqueGroups := removeDuplicateGroups(allGroups)

	appLogger.Info("Starting group validation",
		"total_unique_groups", len(uniqueGroups),
	)

	var errors []string
	successCount := 0

	for _, group := range uniqueGroups {
		appLogger.Debug("Validating group",
			"group_id", group.ID,
			"group_name", group.Name,
			"group_type", group.Type,
		)

		if err := validateSingleGroup(client, group, appLogger); err != nil {
			errorMsg := fmt.Sprintf("Group validation failed for '%s' (%s): %v", group.Name, group.ID, err)

			appLogger.Error("Group validation failed",
				"group_id", group.ID,
				"group_name", group.Name,
				"error", err,
			)

			errors = append(errors, errorMsg)
		} else {
			appLogger.Debug("Group validation successful",
				"group_id", group.ID,
				"group_name", group.Name,
				"group_type", group.Type,
			)

			successCount++
		}
	}

	if len(errors) > 0 {
		appLogger.Error("Group validation completed with failures",
			"success_count", successCount,
			"failure_count", len(errors),
			"total_groups", len(uniqueGroups),
		)

		return fmt.Errorf("group validation failed: %s", strings.Join(errors, "; "))
	}

	appLogger.Info("Successfully validated all groups",
		"total_groups", len(uniqueGroups),
	)

	return nil
}

// validateSingleGroup checks if a single group exists in Azure AD
func validateSingleGroup(client *msgraphsdk.GraphServiceClient, group GroupInfo, appLogger *logger.Logger) error {
	_, err := client.Groups().ByGroupId(group.ID).Get(context.Background(), nil)
	if err != nil {
		appLogger.Debug("Group validation failed via Graph API",
			"group_id", group.ID,
			"group_name", group.Name,
			"error", err,
		)
	}

	return err
}

// removeDuplicateGroups removes duplicate groups based on their ID
func removeDuplicateGroups(groups []GroupInfo) []GroupInfo {
	seen := make(map[string]bool)
	var unique []GroupInfo

	for _, group := range groups {
		if !seen[group.ID] {
			seen[group.ID] = true
			unique = append(unique, group)
		}
	}

	return unique
}

// GetAvailableKeywords returns all available keywords from the mappings
func (gm *GroupMappings) GetAvailableKeywords() []string {
	keywords := make([]string, 0, len(gm.Mappings))
	for keyword := range gm.Mappings {
		keywords = append(keywords, keyword)
	}
	return keywords
}

// PrintGroupSummary prints a summary of groups for a given position (useful for debugging)
func (gm *GroupMappings) PrintGroupSummary(position string, appLogger *logger.Logger) {
	groups := gm.GetGroupsForPosition(position, appLogger)

	appLogger.Info("Group assignment summary for position",
		"position", position,
		"groups_count", len(groups),
	)

	for _, group := range groups {
		appLogger.Debug("Group assignment detail",
			"group_name", group.Name,
			"group_id", group.ID,
			"group_type", group.Type,
		)
	}
}

// ValidateEmailSecurityGroup validates a single email-enabled security group via Graph API
func validateEmailSecurityGroup(client *msgraphsdk.GraphServiceClient, group GroupInfo, appLogger *logger.Logger) error {
	appLogger.Debug("Validating email-enabled security group",
		"group_id", group.ID,
		"group_name", group.Name,
	)

	// Try to get the group using Graph API
	groupObj, err := client.Groups().ByGroupId(group.ID).Get(context.Background(), nil)
	if err != nil {
		appLogger.Error("Email security group not found or inaccessible",
			"group_id", group.ID,
			"group_name", group.Name,
			"error", err,
		)

		return fmt.Errorf("group not found or inaccessible: %w", err)
	}

	// Check if the group has the necessary properties for email-enabled security groups
	if groupObj.GetMailEnabled() == nil || !*groupObj.GetMailEnabled() {
		appLogger.Error("Group is not mail-enabled",
			"group_id", group.ID,
			"group_name", group.Name,
		)

		return fmt.Errorf("group '%s' is not mail-enabled", group.Name)
	}

	if groupObj.GetSecurityEnabled() == nil || !*groupObj.GetSecurityEnabled() {
		appLogger.Error("Group is not security-enabled",
			"group_id", group.ID,
			"group_name", group.Name,
		)

		return fmt.Errorf("group '%s' is not security-enabled", group.Name)
	}

	// Check if group has a mail property (required for Exchange operations)
	if groupObj.GetMail() == nil || *groupObj.GetMail() == "" {
		appLogger.Error("Group does not have an email address configured",
			"group_id", group.ID,
			"group_name", group.Name,
		)

		return fmt.Errorf("group '%s' does not have an email address configured", group.Name)
	}

	appLogger.Info("Email security group validated successfully",
		"group_name", group.Name,
		"group_email", *groupObj.GetMail(),
	)

	return nil
}

// ValidateAllEmailSecurityGroups validates all email-enabled security groups in the mappings
func ValidateAllEmailSecurityGroups(client *msgraphsdk.GraphServiceClient, mappings *GroupMappings, appLogger *logger.Logger) error {
	var allGroups []GroupInfo
	var emailSecurityGroups []GroupInfo

	// Collect all groups from mappings and defaults
	allGroups = append(allGroups, mappings.DefaultGroups...)
	for _, mapping := range mappings.Mappings {
		allGroups = append(allGroups, mapping.Groups...)
	}

	// Filter only email-enabled security groups
	for _, group := range allGroups {
		if strings.ToLower(group.Type) == "mail enabled security" {
			emailSecurityGroups = append(emailSecurityGroups, group)
		}
	}

	// Remove duplicates
	uniqueEmailSecurityGroups := removeDuplicateGroups(emailSecurityGroups)

	if len(uniqueEmailSecurityGroups) == 0 {
		appLogger.Info("No email-enabled security groups found in mappings")

		return nil
	}

	appLogger.Info("Starting email-enabled security groups validation",
		"groups_count", len(uniqueEmailSecurityGroups),
	)

	var errors []string
	successCount := 0

	for _, group := range uniqueEmailSecurityGroups {
		if err := validateEmailSecurityGroup(client, group, appLogger); err != nil {
			errorMsg := fmt.Sprintf("Email security group validation failed for '%s' (%s): %v",
				group.Name, group.ID, err)

			appLogger.Error("Email security group validation failed",
				"group_id", group.ID,
				"group_name", group.Name,
				"error", err,
			)

			errors = append(errors, errorMsg)
		} else {
			successCount++
		}
	}

	appLogger.Info("Email security group validation results",
		"success_count", successCount,
		"failure_count", len(errors),
		"total_groups", len(uniqueEmailSecurityGroups),
	)

	if len(errors) > 0 {
		appLogger.Error("Email security group validation failed",
			"errors", errors,
		)

		return fmt.Errorf("email security group validation failed: %s", strings.Join(errors, "; "))
	}

	appLogger.Info("All email-enabled security groups validated successfully")

	return nil
}

// GenerateEmailSecurityGroupValidationScript creates a PowerShell script to validate email security groups
func GenerateEmailSecurityGroupValidationScript(mappings *GroupMappings, scriptPath string, appLogger *logger.Logger) error {
	var allGroups []GroupInfo
	var emailSecurityGroups []GroupInfo

	// Collect all email-enabled security groups
	allGroups = append(allGroups, mappings.DefaultGroups...)
	for _, mapping := range mappings.Mappings {
		allGroups = append(allGroups, mapping.Groups...)
	}

	for _, group := range allGroups {
		if strings.ToLower(group.Type) == "mail enabled security" {
			emailSecurityGroups = append(emailSecurityGroups, group)
		}
	}

	uniqueEmailSecurityGroups := removeDuplicateGroups(emailSecurityGroups)

	if len(uniqueEmailSecurityGroups) == 0 {
		if appLogger != nil {
			appLogger.Info("No email-enabled security groups to validate")
		}

		return nil
	}

	if appLogger != nil {
		appLogger.Debug("Generating email security group validation script",
			"script_path", scriptPath,
			"groups_count", len(uniqueEmailSecurityGroups),
		)
	}

	script := buildEmailSecurityGroupValidationScript(uniqueEmailSecurityGroups)

	outputDir := paths.ResolveOutputDir()
	fullScriptPath := filepath.Join(outputDir, scriptPath)

	file, err := os.Create(fullScriptPath)
	if err != nil {
		if appLogger != nil {
			appLogger.Error("Failed to create validation script file",
				"script_path", fullScriptPath,
				"error", err,
			)
		}

		return fmt.Errorf("failed to create validation script: %w", err)
	}
	defer file.Close()

	if _, err := file.WriteString(script); err != nil {
		if appLogger != nil {
			appLogger.Error("Failed to write validation script content",
				"error", err,
			)
		}

		return fmt.Errorf("failed to write validation script: %w", err)
	}

	if appLogger != nil {
		appLogger.Info("Generated email security group validation script",
			"script_path", fullScriptPath,
			"groups_count", len(uniqueEmailSecurityGroups),
		)
	}

	return nil
}

// buildEmailSecurityGroupValidationScript constructs the PowerShell validation script
func buildEmailSecurityGroupValidationScript(groups []GroupInfo) string {
	var script strings.Builder

	// Script header
	script.WriteString("# PowerShell script for validating email-enabled security groups\n")
	script.WriteString("# Generated by Hermes application\n")
	script.WriteString(fmt.Sprintf("# Created: %s\n", time.Now().Format("2006-01-02 15:04:05")))
	script.WriteString(fmt.Sprintf("# Total groups to validate: %d\n", len(groups)))
	script.WriteString("# This script requires Exchange Online PowerShell module\n\n")

	// Connection setup
	script.WriteString("# Connect to Exchange Online\n")
	script.WriteString("Write-Host \"Connecting to Exchange Online for validation...\" -ForegroundColor Yellow\n")
	script.WriteString("try {\n")
	script.WriteString("    Connect-ExchangeOnline -ShowBanner:$false\n")
	script.WriteString("    Write-Host \"Successfully connected to Exchange Online\" -ForegroundColor Green\n")
	script.WriteString("} catch {\n")
	script.WriteString("    Write-Error \"Failed to connect to Exchange Online: $_\"\n")
	script.WriteString("    exit 1\n")
	script.WriteString("}\n\n")

	// Initialize counters
	script.WriteString("# Initialize validation counters\n")
	script.WriteString("$validGroups = 0\n")
	script.WriteString("$invalidGroups = 0\n")
	script.WriteString("$errors = @()\n\n")

	// Group validation
	script.WriteString("# Validate email-enabled security groups\n")
	script.WriteString(fmt.Sprintf("Write-Host \"Validating %d email-enabled security groups...\" -ForegroundColor Yellow\n\n", len(groups)))

	for _, group := range groups {
		script.WriteString(fmt.Sprintf("# Validating group: %s\n", group.Name))
		script.WriteString(fmt.Sprintf("Write-Host \"Checking group: %s\" -ForegroundColor Cyan\n", group.Name))
		script.WriteString("try {\n")
		script.WriteString(fmt.Sprintf("    $group = Get-DistributionGroup -Identity '%s' -ErrorAction Stop\n", group.ID))
		script.WriteString("    if ($group) {\n")
		script.WriteString(fmt.Sprintf("        Write-Host \" ✓ Group '%s' found and accessible\" -ForegroundColor Green\n", group.Name))
		script.WriteString("        Write-Host \"   Email: $($group.PrimarySmtpAddress)\" -ForegroundColor Gray\n")
		script.WriteString("        Write-Host \"   Type: $($group.RecipientTypeDetails)\" -ForegroundColor Gray\n")
		script.WriteString("        $validGroups++\n")
		script.WriteString("    }\n")
		script.WriteString("} catch {\n")
		script.WriteString(fmt.Sprintf("    $errorMsg = \"✗ Group '%s' validation failed: $_\"\n", group.Name))
		script.WriteString("    Write-Host \" $errorMsg\" -ForegroundColor Red\n")
		script.WriteString("    $errors += $errorMsg\n")
		script.WriteString("    $invalidGroups++\n")
		script.WriteString("}\n")
		script.WriteString("Write-Host \"\"\n\n")
	}

	// Summary
	script.WriteString("# Validation Summary\n")
	script.WriteString("Write-Host \"=== EMAIL SECURITY GROUP VALIDATION SUMMARY ===\" -ForegroundColor Yellow\n")
	script.WriteString("Write-Host \"Valid groups: $validGroups\" -ForegroundColor Green\n")
	script.WriteString("Write-Host \"Invalid groups: $invalidGroups\" -ForegroundColor $(if($invalidGroups -gt 0) {'Red'} else {'Green'})\n")
	script.WriteString("Write-Host \"Total groups checked: $($validGroups + $invalidGroups)\" -ForegroundColor White\n\n")

	script.WriteString("if ($invalidGroups -gt 0) {\n")
	script.WriteString("    Write-Host \"VALIDATION ERRORS:\" -ForegroundColor Red\n")
	script.WriteString("    foreach ($error in $errors) {\n")
	script.WriteString("        Write-Host \"  $error\" -ForegroundColor Red\n")
	script.WriteString("    }\n")
	script.WriteString("    Write-Host \"\"\n")
	script.WriteString("    Write-Host \"⚠️  Some groups failed validation. The main PowerShell script may encounter errors.\" -ForegroundColor Yellow\n")
	script.WriteString("    Write-Host \"Please resolve these issues before running the user assignment script.\" -ForegroundColor Yellow\n")
	script.WriteString("} else {\n")
	script.WriteString("    Write-Host \"✅ All email-enabled security groups validated successfully!\" -ForegroundColor Green\n")
	script.WriteString("    Write-Host \"The main PowerShell script should run without group-related errors.\" -ForegroundColor Green\n")
	script.WriteString("}\n\n")

	// Cleanup
	script.WriteString("# Disconnect from Exchange Online\n")
	script.WriteString("Write-Host \"Disconnecting from Exchange Online...\" -ForegroundColor Yellow\n")
	script.WriteString("Disconnect-ExchangeOnline -Confirm:$false\n")
	script.WriteString("Write-Host \"Validation script completed\" -ForegroundColor Green\n\n")

	script.WriteString("# Exit with appropriate code\n")
	script.WriteString("if ($invalidGroups -gt 0) {\n")
	script.WriteString("    exit 1\n")
	script.WriteString("} else {\n")
	script.WriteString("    exit 0\n")
	script.WriteString("}\n")

	return script.String()
}
