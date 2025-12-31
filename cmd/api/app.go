package main

import (
	"github.com/gin-gonic/gin"
	"github.com/techies/pizza-tracker/cmd/web"
	"github.com/techies/pizza-tracker/internal/models"
)

// SetupApp decouples the logic from main for testing
func SetupApp(cfg Config) (*gin.Engine, func(), error) {
	// Initialize DB
	db, err := models.InitDB(cfg.DBPath)
	if err != nil {
		return nil, nil, err
	}

	// Cleanup function to close DB later
	cleanup := func() {
		// db.Close() logic here if applicable
	}

	RegisterCustomValidator()

	// Initialize Router
	router := gin.Default()

	if err := web.LoadTemplates(router); err != nil {
		return nil, cleanup, err
	}

	h := NewHandler(db)
	setupRoutes(router, h)

	return router, cleanup, nil
}
