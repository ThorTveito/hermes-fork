package graph

// import (
// 	"context"
// 	"errors"
// 	"testing"

// 	"github.com/microsoftgraph/msgraph-sdk-go/models"
// 	"github.com/stretchr/testify/assert"
// 	"github.com/stretchr/testify/mock"
// 	"github.com/bentduso/hermes/internal/csvParser"
// )

// // MockGraphServiceClient is a mock implementation of the GraphServiceClient
// type MockGraphServiceClient struct {
// 	mock.Mock
// }

// // MockUsersRequestBuilder mocks the users request builder
// type MockUsersRequestBuilder struct {
// 	mock.Mock
// }

// // MockPasswordProfile mocks the password profile
// type MockPasswordProfile struct {
// 	forceChange *bool
// 	password    *string
// }

// func (m *MockPasswordProfile) SetForceChangePasswordNextSignIn(value *bool) {
// 	m.forceChange = value
// }

// func (m *MockPasswordProfile) SetPassword(value *string) {
// 	m.password = value
// }

// func (m *MockPasswordProfile) GetForceChangePasswordNextSignIn() *bool {
// 	return m.forceChange
// }

// func (m *MockPasswordProfile) GetPassword() *string {
// 	return m.password
// }

// // Mock implementation of Users() method
// func (m *MockGraphServiceClient) Users() *MockUsersRequestBuilder {
// 	args := m.Called()
// 	return args.Get(0).(*MockUsersRequestBuilder)
// }

// // Mock implementation of Post() method
// func (m *MockUsersRequestBuilder) Post(ctx context.Context, body models.Userable, requestConfiguration interface{}) (models.Userable, error) {
// 	args := m.Called(ctx, body, requestConfiguration)
// 	return args.Get(0).(models.Userable), args.Error(1)
// }

// // Helper function to create a mock user
// func createMockUser(displayName, id string) *models.User {
// 	user := models.NewUser()
// 	user.SetDisplayName(&displayName)
// 	user.SetId(&id)

// 	givenName := "John"
// 	surname := "Doe"
// 	userPrincipalName := "john.doe@smint.no"
// 	mailNickname := "john.doe"
// 	phone := "+4712345678"
// 	mail := "john.doe@studentmediene.no"
// 	accountEnabled := true

// 	user.SetGivenName(&givenName)
// 	user.SetSurname(&surname)
// 	user.SetUserPrincipalName(&userPrincipalName)
// 	user.SetMailNickname(&mailNickname)
// 	user.SetMobilePhone(&phone)
// 	user.SetMail(&mail)
// 	user.SetAccountEnabled(&accountEnabled)

// 	return user
// }

// // Define a minimal interface for the GraphServiceClient to allow mocking
// type GraphServiceClientInterface interface {
// 	Users() *MockUsersRequestBuilder
// }

// // TestCreateUser_Success tests successful user creation
// func TestCreateUser_Success(t *testing.T) {
// 	// Arrange
// 	mockClient := new(MockGraphServiceClient)
// 	mockUsersBuilder := new(MockUsersRequestBuilder)

// 	userData := csvParser.UserFromCSV{
// 		Name:          "John Doe",
// 		FirstName:     "John",
// 		LastName:      "Doe",
// 		Username:      "john.doe",
// 		Phone:         "+4712345678",
// 		PersonalEmail: "john@personal.com",
// 		Position:      "Developer",
// 	}

// 	expectedUser := createMockUser("John Doe", "12345")

// 	mockClient.On("Users").Return(mockUsersBuilder)
// 	mockUsersBuilder.On("Post", mock.Anything, mock.Anything, mock.Anything).Return(expectedUser, nil)

// 	// Act
// 	result, err := CreateUser(mockClient, userData)

// 	// Assert
// 	assert.NoError(t, err)
// 	assert.NotNil(t, result)
// 	assert.Equal(t, "John Doe", *result.GetDisplayName())
// 	assert.Equal(t, "12345", *result.GetId())

// 	mockClient.AssertExpectations(t)
// 	mockUsersBuilder.AssertExpectations(t)
// }

// // TestCreateUser_Failure tests user creation failure
// func TestCreateUser_Failure(t *testing.T) {
// 	// Arrange
// 	mockClient := new(MockGraphServiceClient)
// 	mockUsersBuilder := new(MockUsersRequestBuilder)

// 	userData := csvParser.UserFromCSV{
// 		Name:          "John Doe",
// 		FirstName:     "John",
// 		LastName:      "Doe",
// 		Username:      "john.doe",
// 		Phone:         "+4712345678",
// 		PersonalEmail: "john@personal.com",
// 		Position:      "Developer",
// 	}

// 	expectedError := errors.New("user already exists")

// 	mockClient.On("Users").Return(mockUsersBuilder)
// 	mockUsersBuilder.On("Post", mock.Anything, mock.Anything, mock.Anything).Return((*models.User)(nil), expectedError)

// 	// Act
// 	result, err := CreateUser(mockClient, userData)

// 	// Assert
// 	assert.Error(t, err)
// 	assert.Nil(t, result)
// 	assert.Contains(t, err.Error(), "user already exists")

// 	mockClient.AssertExpectations(t)
// 	mockUsersBuilder.AssertExpectations(t)
// }

// // TestCreateUser_EmptyName tests user creation with empty name
// func TestCreateUser_EmptyName(t *testing.T) {
// 	// Arrange
// 	mockClient := new(MockGraphServiceClient)
// 	mockUsersBuilder := new(MockUsersRequestBuilder)

// 	userData := csvParser.UserFromCSV{
// 		Name:          "",
// 		FirstName:     "",
// 		LastName:      "",
// 		Username:      "john.doe",
// 		Phone:         "+4712345678",
// 		PersonalEmail: "john@personal.com",
// 		Position:      "Developer",
// 	}

// 	expectedUser := createMockUser("", "12345")

// 	mockClient.On("Users").Return(mockUsersBuilder)
// 	mockUsersBuilder.On("Post", mock.Anything, mock.Anything, mock.Anything).Return(expectedUser, nil)

// 	// Act
// 	result, err := CreateUser(mockClient, userData)

// 	// Assert
// 	assert.NoError(t, err)
// 	assert.NotNil(t, result)
// 	assert.Equal(t, "", *result.GetDisplayName())

// 	mockClient.AssertExpectations(t)
// 	mockUsersBuilder.AssertExpectations(t)
// }

// // TestCreateUser_ValidatesUserPrincipalName tests that the correct UPN is set
// func TestCreateUser_ValidatesUserPrincipalName(t *testing.T) {
// 	// Arrange
// 	mockClient := new(MockGraphServiceClient)
// 	mockUsersBuilder := new(MockUsersRequestBuilder)

// 	userData := csvParser.UserFromCSV{
// 		Name:          "Jane Smith",
// 		FirstName:     "Jane",
// 		LastName:      "Smith",
// 		Username:      "jane.smith",
// 		Phone:         "+4787654321",
// 		PersonalEmail: "jane@personal.com",
// 		Position:      "Manager",
// 	}

// 	expectedUser := createMockUser("Jane Smith", "67890")

// 	mockClient.On("Users").Return(mockUsersBuilder)
// 	mockUsersBuilder.On("Post", mock.Anything, mock.MatchedBy(func(user models.Userable) bool {
// 		// Verify that the user has the correct UserPrincipalName
// 		if u, ok := user.(*models.User); ok {
// 			return *u.GetUserPrincipalName() == "jane.smith@smint.no"
// 		}
// 		return false
// 	}), mock.Anything).Return(expectedUser, nil)

// 	// Act
// 	result, err := CreateUser(mockClient, userData)

// 	// Assert
// 	assert.NoError(t, err)
// 	assert.NotNil(t, result)

// 	mockClient.AssertExpectations(t)
// 	mockUsersBuilder.AssertExpectations(t)
// }

// // TestCreateUser_ValidatesPasswordProfile tests password profile settings
// func TestCreateUser_ValidatesPasswordProfile(t *testing.T) {
// 	// Arrange
// 	mockClient := new(MockGraphServiceClient)
// 	mockUsersBuilder := new(MockUsersRequestBuilder)

// 	userData := csvParser.UserFromCSV{
// 		Name:          "Test User",
// 		FirstName:     "Test",
// 		LastName:      "User",
// 		Username:      "test.user",
// 		Phone:         "+4712345678",
// 		PersonalEmail: "test@personal.com",
// 		Position:      "Tester",
// 	}

// 	expectedUser := createMockUser("Test User", "test123")

// 	mockClient.On("Users").Return(mockUsersBuilder)
// 	mockUsersBuilder.On("Post", mock.Anything, mock.MatchedBy(func(user models.Userable) bool {
// 		// Verify password profile settings
// 		if u, ok := user.(*models.User); ok {
// 			profile := u.GetPasswordProfile()
// 			return profile != nil &&
// 				   *profile.GetForceChangePasswordNextSignIn() == true &&
// 				   *profile.GetPassword() == "TempPassword123!"
// 		}
// 		return false
// 	}), mock.Anything).Return(expectedUser, nil)

// 	// Act
// 	result, err := CreateUser(mockClient, userData)

// 	// Assert
// 	assert.NoError(t, err)
// 	assert.NotNil(t, result)

// 	mockClient.AssertExpectations(t)
// 	mockUsersBuilder.AssertExpectations(t)
// }

// // TestCreateUserWithDefaults tests the convenience function
// func TestCreateUserWithDefaults(t *testing.T) {
// 	// Arrange
// 	mockClient := new(MockGraphServiceClient)
// 	mockUsersBuilder := new(MockUsersRequestBuilder)

// 	displayName := "Default User"
// 	mailNickname := "default.user"
// 	userPrincipalName := "default.user@smint.no"

// 	expectedUser := createMockUser(displayName, "default123")

// 	mockClient.On("Users").Return(mockUsersBuilder)
// 	mockUsersBuilder.On("Post", mock.Anything, mock.Anything, mock.Anything).Return(expectedUser, nil)

// 	// Act
// 	result, err := CreateUserWithDefaults(mockClient, displayName, mailNickname, userPrincipalName)

// 	// Assert
// 	assert.NoError(t, err)
// 	assert.NotNil(t, result)
// 	assert.Equal(t, displayName, *result.GetDisplayName())

// 	mockClient.AssertExpectations(t)
// 	mockUsersBuilder.AssertExpectations(t)
// }

// // TestGenerateTemporaryPassword tests password generation
// func TestGenerateTemporaryPassword(t *testing.T) {
// 	// Act
// 	password := GenerateTemporaryPassword()

// 	// Assert
// 	assert.NotEmpty(t, password)
// 	assert.Equal(t, "TempPassword123!", password)
// 	assert.Contains(t, password, "!")
// 	assert.Contains(t, password, "123")
// }

// // TestUserDataMapping tests that UserFromCSV data is properly mapped to UserData
// func TestUserDataMapping(t *testing.T) {
// 	// Arrange
// 	csvUser := csvParser.UserFromCSV{
// 		Name:          "Alice Johnson",
// 		FirstName:     "Alice",
// 		LastName:      "Johnson",
// 		Username:      "alice.johnson",
// 		Phone:         "+4798765432",
// 		PersonalEmail: "alice@personal.com",
// 		Position:      "Analyst",
// 	}

// 	// Act - This tests the mapping logic inside CreateUser
// 	userData := UserData{
// 		Name:                csvUser.Name,
// 		FirstName:           csvUser.FirstName,
// 		LastName:            csvUser.LastName,
// 		Username:            csvUser.Username,
// 		Phone:               csvUser.Phone,
// 		PersonalEmail:       csvUser.PersonalEmail,
// 		Position:            csvUser.Position,
// 		Password:            GenerateTemporaryPassword(),
// 		ForcePasswordChange: true,
// 		AccountEnabled:      true,
// 	}

// 	// Assert
// 	assert.Equal(t, "Alice Johnson", userData.Name)
// 	assert.Equal(t, "Alice", userData.FirstName)
// 	assert.Equal(t, "Johnson", userData.LastName)
// 	assert.Equal(t, "alice.johnson", userData.Username)
// 	assert.Equal(t, "+4798765432", userData.Phone)
// 	assert.Equal(t, "alice@personal.com", userData.PersonalEmail)
// 	assert.Equal(t, "Analyst", userData.Position)
// 	assert.Equal(t, "TempPassword123!", userData.Password)
// 	assert.True(t, userData.ForcePasswordChange)
// 	assert.True(t, userData.AccountEnabled)
// }

// // TestCreateUser_VerifyEmailSettings tests that both email addresses are set correctly
// func TestCreateUser_VerifyEmailSettings(t *testing.T) {
// 	// Arrange
// 	mockClient := new(MockGraphServiceClient)
// 	mockUsersBuilder := new(MockUsersRequestBuilder)

// 	userData := csvParser.UserFromCSV{
// 		Name:          "Email Test",
// 		FirstName:     "Email",
// 		LastName:      "Test",
// 		Username:      "email.test",
// 		Phone:         "+4712345678",
// 		PersonalEmail: "email@personal.com",
// 		Position:      "Tester",
// 	}

// 	expectedUser := createMockUser("Email Test", "email123")

// 	mockClient.On("Users").Return(mockUsersBuilder)
// 	mockUsersBuilder.On("Post", mock.Anything, mock.MatchedBy(func(user models.Userable) bool {
// 		// Verify email settings
// 		if u, ok := user.(*models.User); ok {
// 			return *u.GetMail() == "email.test@studentmediene.no" &&
// 				   *u.GetUserPrincipalName() == "email.test@smint.no"
// 		}
// 		return false
// 	}), mock.Anything).Return(expectedUser, nil)

// 	// Act
// 	result, err := CreateUser(mockClient, userData)

// 	// Assert
// 	assert.NoError(t, err)
// 	assert.NotNil(t, result)

// 	mockClient.AssertExpectations(t)
// 	mockUsersBuilder.AssertExpectations(t)
// }
