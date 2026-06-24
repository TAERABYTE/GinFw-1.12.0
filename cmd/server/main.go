package main

import (
	"log"

	"go-gin-clean-arch/config"
	"go-gin-clean-arch/internal/repository"
	"go-gin-clean-arch/internal/router"
	"go-gin-clean-arch/internal/service"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := config.NewDatabase(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	log.Println("Database connected and migrated successfully")

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	noteRepo := repository.NewNoteRepository(db)

	// Initialize services
	authService := service.NewAuthService(userRepo)
	noteService := service.NewNoteService(noteRepo)

	// Setup router
	r := router.Setup(authService, noteService)

	// Start server
	log.Printf("Server starting on port %s...", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}