package handler

import (
	"net/http"
	"sync"

	"alan-shop/backend/server"
)

var (
	once   sync.Once
	engine http.Handler
)

// Handler is the Vercel Go Serverless Function entrypoint for /api/*
func Handler(w http.ResponseWriter, r *http.Request) {
	once.Do(func() {
		engine = server.NewHandler()
	})
	engine.ServeHTTP(w, r)
}
