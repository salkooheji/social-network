package main

import (
	"log"
	"math/rand"
	"net/http"
	"time"

	"socialNetwork/pkg/config"
	"socialNetwork/pkg/db"
	"socialNetwork/pkg/routes"
	"socialNetwork/pkg/websocket"
	"socialNetwork/pkg/middleware" // Make sure you have this
)

func main() {
	// Seed random number generator
	rand.Seed(time.Now().UnixNano())

	// Load configuration
	cfg := config.LoadConfig()

	// Initialize database
	database, err := db.InitDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Seed database with fake data
	seeder := db.NewSeeder(database)
	if err := seeder.Seed(); err != nil {
		log.Fatalf("Failed to seed database: %v", err)
	}

	// Setup API routes
	apiRouter := routes.SetupRoutes()

	// Wrap API router with CORS middleware
	corsWrappedRouter := middleware.CORSMiddleware(apiRouter)

	// Create a new multiplexer for raw WebSocket and API
	mux := http.NewServeMux()

	// Serve WebSocket via raw HTTP
	mux.HandleFunc("/ws", websocket.HandleConnections)

	// Serve wrapped API routes
	mux.Handle("/", corsWrappedRouter)

	// Start the WebSocket hub
	go websocket.GetHub().Run()

	// Start the HTTP server
	log.Printf("Server starting on port %s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, mux); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
