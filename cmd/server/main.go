package main

import (
	"log"
	"net/http"
	"time"

	"github.com/SaroarShahan/olx-api/internal/config"
	"github.com/SaroarShahan/olx-api/internal/database"
	"github.com/SaroarShahan/olx-api/internal/handlers"
)

func main() {
	cfg := config.MustLoad()
	_, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	log.Println("The olx server starting...")

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handlers.Healthz)
	mux.HandleFunc("GET /{$}", handlers.Root)
	mux.HandleFunc("/", handlers.NotFound)

	srv := http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout:  time.Second * 60,
	}

	log.Printf("Server is listening on %s", srv.Addr)
	log.Printf("Database is running....")

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
