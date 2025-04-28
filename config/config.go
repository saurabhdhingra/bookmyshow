package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds the application configuration
type Config struct {
	JWTSecret     string
	JWTExpiration time.Duration
	APIPort       string
}

// NewConfig creates a new application configuration from environment variables
func NewConfig() *Config {
	// Default JWT expiration: 24 hours
	jwtExp := 24 * time.Hour
	
	// Try to parse JWT expiration from env, if set
	if expStr := os.Getenv("JWT_EXPIRATION_HOURS"); expStr != "" {
		if exp, err := strconv.Atoi(expStr); err == nil && exp > 0 {
			jwtExp = time.Duration(exp) * time.Hour
		}
	}
	
	return &Config{
		JWTSecret:     os.Getenv("JWT_SECRET"),
		JWTExpiration: jwtExp,
		APIPort:       os.Getenv("API_PORT"),
	}
} 