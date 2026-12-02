package main

import (
	"log"
	"net/http"
	"time"

	"github.com/SaroarShahan/olx-api/internal/config"
	"github.com/SaroarShahan/olx-api/internal/handlers"
)

func main() {
	cfg := config.MustLoad()

	log.Println("The olx server starting...")

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handlers.Healthz)
	mux.HandleFunc("GET /{$}", handlers.NotFound)
	mux.HandleFunc("/", handlers.Root)

	srv := http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout:  time.Second * 60,
	}

	log.Printf("Server is listening on %s", srv.Addr)

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
