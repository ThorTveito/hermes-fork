package config

import (
	"log"
	"os"

	"github.com/bentduso/hermes/pkg/logger"
	"github.com/joho/godotenv"
)

type Config struct {
	TenantID     string
	ClientID     string
	ClientSecret string
	// Add User credential for email sending
	Username string
	Password string
}

// LoadConfig loads configuration from environment variables with a default logger.
func LoadConfig() Config {
	return LoadConfigWithLogger(nil)
}

// LoadConfigWithLogger loads configuration from environment variables with structured logging.
func LoadConfigWithLogger(appLogger *logger.Logger) Config {
	if appLogger != nil {
		appLogger.Debug("Loading configuration from environment")
	}

	// Try to find and load any .env file
	err := loadEnvFile()
	if err != nil {
		if appLogger != nil {
			appLogger.Error("Error loading .env file", "error", err)
		} else {
			log.Printf("Error loading .env file: %v", err)
		}
		log.Fatal("Error loading .env file")
	}

	config := Config{
		TenantID:     os.Getenv("AZURE_TENANT_ID"),
		ClientID:     os.Getenv("AZURE_CLIENT_ID"),
		ClientSecret: os.Getenv("AZURE_CLIENT_SECRET"),
		Username:     os.Getenv("M365_USERNAME"),
		Password:     os.Getenv("M365_PASSWORD"),
	}

	if appLogger != nil {
		appLogger.Info("Configuration loaded successfully",
			"has_tenant_id", config.TenantID != "",
			"has_client_id", config.ClientID != "",
			"has_client_secret", config.ClientSecret != "",
			"has_username", config.Username != "",
			"has_password", config.Password != "",
		)
	}

	return config
}

// loadEnvFile attempts to load environment variables from various .env files
func loadEnvFile() error {
	// Try different .env file locations in order of preference
	envFiles := []string{
		"secrets.env",
		".env",
		"config.env",
	}

	var lastErr error
	for _, envFile := range envFiles {
		err := godotenv.Load(envFile)
		if err == nil {
			return nil // Successfully loaded
		}
		lastErr = err
	}

	// If we get here, none of the files could be loaded
	return lastErr
}
