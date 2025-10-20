package graph

import (
	"context"
	"fmt"

	"github.com/bentduso/hermes/internal/csv"
	"github.com/bentduso/hermes/pkg/logger"
	"github.com/bentduso/hermes/pkg/password"
	msgraphsdk "github.com/microsoftgraph/msgraph-sdk-go"
	"github.com/microsoftgraph/msgraph-sdk-go/models"
)

// UserData represents the data needed to create a new user
type UserData struct {
	Name                string
	FirstName           string // First name extracted from Name
	LastName            string // Last name extracted from Name
	Username            string // Needed, created from Name using the username generation logic
	Phone               string // Norwegian phone number with +47 prefix
	PersonalEmail       string
	Position            string // Stilling
	Password            string
	ForcePasswordChange bool
	AccountEnabled      bool
}

// CreateUser creates a new user in Azure AD using Microsoft Graph API

func CreateUser(client *msgraphsdk.GraphServiceClient, userData csv.Applicant, appLogger *logger.Logger) (*models.User, string, error) {
	appLogger.Debug("Starting user creation process",
		"name", userData.Name,
		"username", userData.Username,
		"position", userData.Position,
	)

	newUserData := UserData{
		Name:                userData.Name,
		FirstName:           userData.FirstName,
		LastName:            userData.LastName,
		Username:            userData.Username,
		Phone:               userData.PhoneNumber,
		PersonalEmail:       userData.Email,
		Position:            userData.Position,
		Password:            GenerateTemporaryPassword(appLogger),
		ForcePasswordChange: true, // Force user to change password on first login
		AccountEnabled:      true, // Enable account immediately
	}

	appLogger.Debug("User data prepared for creation",
		"display_name", newUserData.Name,
		"given_name", newUserData.FirstName,
		"surname", newUserData.LastName,
		"mail_nickname", newUserData.Username,
		"mobile_phone", newUserData.Phone,
		"account_enabled", newUserData.AccountEnabled,
		"force_password_change", newUserData.ForcePasswordChange,
	)

	// Create new user object
	newUser := models.NewUser()

	// Set basic user properties
	newUser.SetDisplayName(&newUserData.Name)
	newUser.SetGivenName(&newUserData.FirstName) // Assuming FirstName is used as GivenName
	newUser.SetSurname(&newUserData.LastName)    // Assuming LastName is used as Surname

	newUser.SetMailNickname(&newUserData.Username) // Assuming Username is used as MailNickname
	newUser.SetMobilePhone(&newUserData.Phone)
	userPrincipalName := newUserData.Username + "@smint.no"
	newUser.SetUserPrincipalName(&userPrincipalName) // Assuming domain is fixed
	userStudentmedieneMail := newUserData.Username + "@studentmediene.no"
	newUser.SetMail(&userStudentmedieneMail) // Assuming domain is fixed
	newUser.SetAccountEnabled(&newUserData.AccountEnabled)

	// Set password profile
	passwordProfile := models.NewPasswordProfile()
	passwordProfile.SetForceChangePasswordNextSignIn(&newUserData.ForcePasswordChange)
	passwordProfile.SetPassword(&newUserData.Password)
	newUser.SetPasswordProfile(passwordProfile)

	appLogger.Debug("Creating user in Azure AD",
		"user_principal_name", userPrincipalName,
		"mail", userStudentmedieneMail,
	)

	// Create the user
	createdUser, err := client.Users().Post(context.TODO(), newUser, nil)
	if err != nil {
		appLogger.Error("Failed to create user in Azure AD",
			"error", err,
			"user_principal_name", userPrincipalName,
			"display_name", newUserData.Name,
			"username", newUserData.Username,
		)

		return nil, "", err
	}

	appLogger.Info("Successfully created user in Azure AD",
		"display_name", *createdUser.GetDisplayName(),
		"user_id", *createdUser.GetId(),
		"user_principal_name", *createdUser.GetUserPrincipalName(),
		"username", newUserData.Username,
		"position", newUserData.Position,
	)

	user, ok := createdUser.(*models.User)
	if !ok {
		appLogger.Error("Failed to assert created user to *models.User",
			"user_id", *createdUser.GetId(),
			"display_name", *createdUser.GetDisplayName(),
		)

		return nil, newUserData.Password, fmt.Errorf("failed to assert created user to *models.User")
	}
	return user, newUserData.Password, nil
}

// GenerateTemporaryPassword generates a temporary password for new users
// In a production environment, you might want to use a more sophisticated password generator
func GenerateTemporaryPassword(appLogger *logger.Logger) string {
	password, err := password.Generate()
	if err != nil {
		// logger.LogError(fmt.Sprintf("Failed to generate secure password: %v", err))
		appLogger.Error("Failed to generate secure password", "error", err)

		// Fallback to a simple password if generation fails
		return "TempPass123!"
	}

	return password
}
