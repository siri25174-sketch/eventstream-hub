// cmd/server/main.go
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"eventstream-hub/internal/api"
	"eventstream-hub/internal/batcher"
	"eventstream-hub/internal/config"
	"eventstream-hub/internal/stats"

	// Register output formats
	_ "eventstream-hub/internal/output/csv"
)

func main() {
	cfg := config.Load()

	log.Println("════════════════════════════════════════")
	log.Println("║     EventStream Hub - Starting        ║")
	log.Println("════════════════════════════════════════")
	log.Printf("Output format: %s", cfg.OutputFormat)
	log.Printf("Data directory: %s", cfg.DataDir)
	log.Printf("Batch interval: %v", cfg.BatchInterval)
	log.Printf("Port: %s", cfg.Port)

	b, err := batcher.NewBatcher(cfg)
	if err != nil {
		log.Fatalf("Failed to create batcher: %v", err)
	}
	defer b.Close()

	statsService := stats.NewStats(cfg)
	router := api.NewRouter(b, statsService, cfg)
	
	// Update open files count periodically
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			openCount := b.GetOpenFileCount()
			statsService.UpdateOpenFiles(openCount)
		}
	}()

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  5 * time.Minute,
		WriteTimeout: 10 * time.Second,
	}

	// Graceful shutdown
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGTERM)

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	log.Printf("Server started on port %s", cfg.Port)
	log.Printf("Dashboard available at http://localhost:%s", cfg.Port)

	<-done
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server shutdown failed: %v", err)
	}
}
