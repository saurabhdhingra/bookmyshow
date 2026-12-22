package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/yourusername/bookmyshow/config"
	"github.com/yourusername/bookmyshow/database"
	"github.com/yourusername/bookmyshow/router"
)

func main() {
	// Load environment variables from a .env file when present. In containers
	// and other deployments the variables are supplied by the environment, so a
	// missing file is not an error.
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, relying on environment variables")
	}

	// Initialize database connection
	db, err := database.Connect()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Configure the application
	appConfig := config.NewConfig()

	// Set up the router
	r := router.SetupRouter(db, appConfig)

	// Start the server
	port := os.Getenv("API_PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server running on port %s\n", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
