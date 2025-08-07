package main

import (
	"github.com/joho/godotenv"
	"log"
	"os"
	"strconv"
)

// Config golds the applications configuration settings
type Config struct {
	AppPort     int
	DatabaseURL string
	// Add additional settings as needed
}

var AppConfig *Config

// Loadconfig initializes and loads application configurations
func LoadConfig() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found or error loading .env", err)
	}

	AppConfig = &Config{}

	portStr := os.Getenv("APP_PORT")
	if portStr == "" {
		portStr = "8080"
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		log.Fatalf("Invalid APP_PORT value '%s': %v", portStr, err)
	}
	AppConfig.AppPort = port

	AppConfig.DatabaseURL = os.Getenv("DATABASE_URL")
	if AppConfig.DatabaseURL == "" {
		log.Fatalf("DATABASE_URL environment variable is not set.")
	}

	log.Println("Configuration loaded")
	log.Printf("AppPort: %d", AppConfig.AppPort)
	log.Printf("DatabaseURL: %s", AppConfig.DatabaseURL)
}
