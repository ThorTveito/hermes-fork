package graph

import (
	azidentity "github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/bentduso/hermes/internal/config"
	"github.com/bentduso/hermes/pkg/logger"
	auth "github.com/microsoft/kiota-authentication-azure-go"
	msgraphsdk "github.com/microsoftgraph/msgraph-sdk-go"
)

// NewClient creates a new Microsoft Graph client with ClientSecretCredential
func NewClient(config config.Config, appLogger *logger.Logger) (*msgraphsdk.GraphServiceClient, error) {
	appLogger.Debug("Creating Azure AD ClientSecretCredential",
		"tenant_id", config.TenantID,
		"client_id", config.ClientID,
	)

	// 🔑 Create Azure AD authentication credential with client ID and secret
	cred, err := azidentity.NewClientSecretCredential(config.TenantID, config.ClientID, config.ClientSecret, nil)
	if err != nil {
		appLogger.Error("Failed to create Azure AD ClientSecretCredential",
			"error", err,
			"tenant_id", config.TenantID,
			"client_id", config.ClientID,
		)

		return nil, err
	}

	appLogger.Debug("Creating AzureIdentityAuthenticationProvider")

	// ✅ Wrap the credential in an AzureIdentityAuthenticationProvider
	authProvider, err := auth.NewAzureIdentityAuthenticationProviderWithScopes(
		cred,
		[]string{"https://graph.microsoft.com/.default"}, // standard scope for client credentials
	)
	if err != nil {
		appLogger.Error("Failed to create AzureIdentityAuthenticationProvider",
			"error", err,
			"scope", "https://graph.microsoft.com/.default",
		)

		return nil, err
	}

	appLogger.Debug("Creating GraphRequestAdapter")

	// ✅ Use authProvider to create a request adapter
	adapter, err := msgraphsdk.NewGraphRequestAdapter(authProvider)
	if err != nil {
		appLogger.Error("Failed to create GraphRequestAdapter", "error", err)

		return nil, err
	}

	// ✅ Use the adapter to create a GraphServiceClient
	graphClient := msgraphsdk.NewGraphServiceClient(adapter)

	appLogger.Info("Microsoft Graph client created successfully",
		"authentication_type", "ClientSecretCredential",
	)

	return graphClient, nil
}

// NewClientWithUserCredentials creates a new Microsoft Graph client using user credentials (ROPC flow)
func NewClientWithUserCredentials(config config.Config, appLogger *logger.Logger) (*msgraphsdk.GraphServiceClient, error) {
	appLogger.Debug("Creating Azure AD UsernamePasswordCredential",
		"tenant_id", config.TenantID,
		"client_id", config.ClientID,
		"username", config.Username)

	// 🔑 Create Azure AD authentication credential with username and password (ROPC flow)
	cred, err := azidentity.NewUsernamePasswordCredential(config.TenantID, config.ClientID, config.Username, config.Password, nil)
	if err != nil {
		appLogger.Error("Failed to create Azure AD UsernamePasswordCredential",
			"error", err,
			"tenant_id", config.TenantID,
			"client_id", config.ClientID,
			"username", config.Username,
		)

		return nil, err
	}

	// ✅ Wrap the credential in an AzureIdentityAuthenticationProvider
	authProvider, err := auth.NewAzureIdentityAuthenticationProviderWithScopes(
		cred,
		[]string{"https://graph.microsoft.com/Mail.Send", "https://graph.microsoft.com/User.Read"}, // specific scopes for sending mail
	)
	if err != nil {
		appLogger.Error("Failed to create AzureIdentityAuthenticationProvider for user credentials",
			"error", err,
			"scopes", []string{"Mail.Send", "User.Read"},
		)

		return nil, err
	}

	// ✅ Use authProvider to create a request adapter
	adapter, err := msgraphsdk.NewGraphRequestAdapter(authProvider)
	if err != nil {
		appLogger.Error("Failed to create GraphRequestAdapter for user credentials", "error", err)

		return nil, err
	}

	// ✅ Use the adapter to create a GraphServiceClient
	graphClient := msgraphsdk.NewGraphServiceClient(adapter)

	appLogger.Info("Microsoft Graph client created successfully",
		"authentication_type", "UsernamePasswordCredential",
		"username", config.Username,
	)

	return graphClient, nil
}

// NewClientForMailWithAppPermissions creates a client specifically for sending mail using application permissions
// This allows sending mail on behalf of any user without user credentials
func NewClientForMailWithAppPermissions(config config.Config, appLogger *logger.Logger) (*msgraphsdk.GraphServiceClient, error) {
	appLogger.Debug("Creating Azure AD ClientSecretCredential for mail with app permissions",
		"tenant_id", config.TenantID,
		"client_id", config.ClientID,
	)

	// 🔑 Create Azure AD authentication credential with client ID and secret
	cred, err := azidentity.NewClientSecretCredential(config.TenantID, config.ClientID, config.ClientSecret, nil)
	if err != nil {
		appLogger.Error("Failed to create Azure AD ClientSecretCredential for mail",
			"error", err,
			"tenant_id", config.TenantID,
			"client_id", config.ClientID)
		return nil, err
	}

	// ✅ Wrap the credential in an AzureIdentityAuthenticationProvider with mail-specific scopes
	authProvider, err := auth.NewAzureIdentityAuthenticationProviderWithScopes(
		cred,
		[]string{"https://graph.microsoft.com/.default"}, // Application permissions use .default scope
	)
	if err != nil {
		appLogger.Error("Failed to create AzureIdentityAuthenticationProvider for mail",
			"error", err,
			"scope", "https://graph.microsoft.com/.default",
		)

		return nil, err
	}

	// ✅ Use authProvider to create a request adapter
	adapter, err := msgraphsdk.NewGraphRequestAdapter(authProvider)
	if err != nil {
		appLogger.Error("Failed to create GraphRequestAdapter for mail", "error", err)

		return nil, err
	}

	// ✅ Use the adapter to create a GraphServiceClient
	graphClient := msgraphsdk.NewGraphServiceClient(adapter)

	appLogger.Info("Microsoft Graph client created successfully for mail",
		"authentication_type", "ClientSecretCredential",
		"permissions_type", "Application",
	)

	return graphClient, nil
}
