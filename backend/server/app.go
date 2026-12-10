package server

import (
	"context"
	"log"
	"net/http"
	"time"

	"alan-shop/backend/internal/config"
	"alan-shop/backend/internal/database"
	"alan-shop/backend/internal/router"
)

// NewHandler initializes the configuration, database store (Neon PostgreSQL or in-memory fallback),
// and returns the configured HTTP handler. Used by Vercel Serverless Functions and tests.
func NewHandler() http.Handler {
	cfg := config.Load()
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()

	store, err := database.NewStore(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Printf("error connecting to Neon DB, falling back to memory store: %v", err)
		store = database.NewMemoryStore()
	}
	return router.New(cfg, store)
}
