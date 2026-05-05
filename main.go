package main

import (
	"belize-holidays-api/database"
	"belize-holidays-api/routes"
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	// Initialize database connection
	if err := database.InitDB(); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.CloseDB()

	// Seed database with initial data if SEED_DB environment variable is set
	if os.Getenv("SEED_DB") == "true" {
		if err := database.SeedHolidays(); err != nil {
			log.Fatalf("Failed to seed database: %v", err)
		}
	}

	// Setup routes
	mux := http.NewServeMux()
	routes.SetupRoutes(mux)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	fmt.Printf("🇧🇿  Belize Holidays API running on http://localhost:%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
