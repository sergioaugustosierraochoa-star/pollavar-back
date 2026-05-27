package main

import (
	"context"
	"log"
	"net/http"

	"pollavar-back/internal/platform/bootstrap"
	"pollavar-back/internal/platform/config"
)

func main() {
	cfg := config.Load()
	app, err := bootstrap.NewApp(context.Background(), cfg)
	if err != nil {
		log.Fatalf("bootstrap failed: %v", err)
	}
	defer app.Close()

	server := &http.Server{
		Addr:              cfg.APIAddr,
		Handler:           app.Handler,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
	}

	log.Printf("pollavar api listening on %s", cfg.APIAddr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("api stopped: %v", err)
	}
}
