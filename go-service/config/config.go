package config

import (
	"os"
)

type Config struct {
	Port           string
	BackendAPIURL  string
	JWTAccessToken string
}

// LoadConfig loads configuration from environment variables with defaults
func LoadConfig() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	backendAPIURL := os.Getenv("BACKEND_API_URL")
	if backendAPIURL == "" {
		backendAPIURL = "http://localhost:5007"
	}

	jwtAccessToken := os.Getenv("JWT_ACCESS_TOKEN")

	return &Config{
		Port:           port,
		BackendAPIURL:  backendAPIURL,
		JWTAccessToken: jwtAccessToken,
	}
}
