package graph

import (
	"context"
	"fmt"
	"strings"

	"github.com/bentduso/hermes/internal/groups"
	"github.com/bentduso/hermes/pkg/logger"
	msgraphsdk "github.com/microsoftgraph/msgraph-sdk-go"
	"github.com/microsoftgraph/msgraph-sdk-go/models"
)

//TODO: Add all users to SmintAktive group, because this automatically gives them a license
// Super important to ensure that all users have the necessary licenses for using Microsoft 365 services.

// AddUserToGroups adds a user to multiple groups based on group IDs
func AddUserToGroups(client *msgraphsdk.GraphServiceClient, userId string, groupIds []string, appLogger *logger.Logger) error {
	appLogger.Debug("Starting group assignment process",
		"user_id", userId,
		"groups_count", len(groupIds),
	)

	var errors []string
	successCount := 0

	for _, groupId := range groupIds {
		if err := addUserToGroupById(client, userId, groupId, appLogger); err != nil {
			errorMsg := fmt.Sprintf("Failed to add user %s to group %s: %v", userId, groupId, err)

			appLogger.Error("Group assignment failed",
				"user_id", userId,
				"group_id", groupId,
				"error", err)

			errors = append(errors, errorMsg)
		} else {
			appLogger.Debug("Successfully added user to group",
				"user_id", userId,
				"group_id", groupId,
			)

			successCount++
		}
	}

	if len(errors) > 0 {
		appLogger.Error("Group assignment completed with failures",
			"user_id", userId,
			"success_count", successCount,
			"failure_count", len(errors),
			"total_groups", len(groupIds),
		)

		return fmt.Errorf("failed to add user to %d groups", len(errors))
	}

	appLogger.Info("Successfully added user to all groups",
		"user_id", userId,
		"groups_count", len(groupIds),
	)

	return nil
}

// addUserToGroupById adds a user to a single group by group ID
func addUserToGroupById(client *msgraphsdk.GraphServiceClient, userId string, groupId string, appLogger *logger.Logger) error {
	appLogger.Debug("Adding user to group",
		"user_id", userId,
		"group_id", groupId,
	)

	// Create directory object reference for the user
	requestBody := models.NewReferenceCreate()
	odataId := fmt.Sprintf("https://graph.microsoft.com/v1.0/directoryObjects/%s", userId)
	requestBody.SetOdataId(&odataId)

	// Add user to the group
	err := client.Groups().ByGroupId(groupId).Members().Ref().Post(
		context.Background(),
		requestBody,
		nil,
	)

	if err != nil {
		// Check if the error is because user is already in the group
		if strings.Contains(err.Error(), "already exists") || strings.Contains(err.Error(), "already a member") {
			appLogger.Debug("User is already a member of group",
				"user_id", userId,
				"group_id", groupId,
			)

			return nil
		}

		appLogger.Error("Failed to add user to group",
			"user_id", userId,
			"group_id", groupId,
			"error", err,
		)

		return err
	}

	return nil
}

// ProcessUserGroupAssignment handles the complete group assignment process for a user
func ProcessUserGroupAssignment(client *msgraphsdk.GraphServiceClient, userId string, position string, mappingsFile string, appLogger *logger.Logger) error {
	appLogger.Debug("Processing user group assignment",
		"user_id", userId,
		"position", position,
		"mappings_file", mappingsFile,
	)

	// Load group mappings
	mappings, err := groups.LoadGroupMappings(mappingsFile, appLogger)
	if err != nil {
		appLogger.Error("Failed to load group mappings",
			"error", err,
			"mappings_file", mappingsFile,
		)

		return fmt.Errorf("failed to load group mappings: %w", err)
	}

	// Get groups for the user's position
	userGroups := mappings.GetGroupsForPosition(position, appLogger)
	if len(userGroups) == 0 {
		appLogger.Warn("No groups found for position",
			"position", position,
			"user_id", userId,
		)

		return nil
	}

	appLogger.Info("Found groups for position",
		"position", position,
		"groups_count", len(userGroups),
		"user_id", userId,
	)

	// Print summary for debugging
	mappings.PrintGroupSummary(position, appLogger)

	// Add user to groups
	return groups.AddUserToGroups(client, userId, userGroups, appLogger)
}

// ListUserGroups lists all groups a user is a member of
func ListUserGroups(client *msgraphsdk.GraphServiceClient, userId string, appLogger *logger.Logger) ([]models.Groupable, error) {
	appLogger.Debug("Retrieving user group memberships",
		"user_id", userId,
	)

	groups, err := client.Users().ByUserId(userId).MemberOf().Get(context.Background(), nil)
	if err != nil {
		appLogger.Error("Failed to get groups for user",
			"user_id", userId,
			"error", err,
		)

		return nil, err
	}

	var userGroups []models.Groupable
	if groups != nil && groups.GetValue() != nil {
		for _, item := range groups.GetValue() {
			if group, ok := item.(models.Groupable); ok {
				userGroups = append(userGroups, group)
			}
		}
	}

	appLogger.Info("Retrieved user group memberships",
		"user_id", userId,
		"groups_count", len(userGroups),
	)

	return userGroups, nil
}

// RemoveUserFromGroup removes a user from a specific group
func RemoveUserFromGroup(client *msgraphsdk.GraphServiceClient, userId string, groupId string, appLogger *logger.Logger) error {
	appLogger.Debug("Removing user from group",
		"user_id", userId,
		"group_id", groupId,
	)

	err := client.Groups().ByGroupId(groupId).Members().ByDirectoryObjectId(userId).Ref().Delete(
		context.Background(),
		nil,
	)

	if err != nil {
		appLogger.Error("Failed to remove user from group",
			"user_id", userId,
			"group_id", groupId,
			"error", err,
		)

		return err
	}

	appLogger.Info("Successfully removed user from group",
		"user_id", userId,
		"group_id", groupId,
	)

	return nil
}

// ValidateGroupAccess validates that the application has access to manage the specified groups
func ValidateGroupAccess(client *msgraphsdk.GraphServiceClient, mappingsFile string, appLogger *logger.Logger) error {
	// Load group mappings
	mappings, err := groups.LoadGroupMappings(mappingsFile, appLogger)
	if err != nil {
		appLogger.Error("Failed to load group mappings for validation",
			"error", err,
			"mappings_file", mappingsFile,
		)

		return fmt.Errorf("failed to load group mappings: %w", err)
	}

	// Validate all groups
	return groups.ValidateGroupMappings(client, mappings, appLogger)
}
