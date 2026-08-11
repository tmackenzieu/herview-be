package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/herview/herview-be/internal/config"
	"github.com/herview/herview-be/internal/db"
	"github.com/herview/herview-be/internal/handlers"
	"github.com/herview/herview-be/internal/middleware"
)

func main() {
	cfg := config.Load()

	pool, err := db.NewPool(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database error: %v", err)
	}
	if pool != nil {
		defer pool.Close()
		log.Println("connected to database")
	} else {
		log.Println("starting without a database connection (DATABASE_URL not set)")
	}

	contactHandler := handlers.NewContactHandler(pool)

	r := chi.NewRouter()
	r.Use(chimw.Recoverer)
	r.Use(middleware.Logger)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.AllowOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	r.Get("/health", handlers.Health)

	r.Route("/api", func(api chi.Router) {
		api.Post("/contact", contactHandler.Create)
	})

	log.Printf("herview-be listening on :%s (env=%s)", cfg.Port, cfg.Env)
	if err := http.ListenAndServe(":"+cfg.Port, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
