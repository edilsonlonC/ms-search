package main

import (
	"context"
	"log"
	"ms-search-products/internal/adapters/api"
	kafka_messaging "ms-search-products/internal/adapters/messaging/kafka"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	log.Println("Starting ms-search-products service...")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	log.Println("Initializing Kafka consumer...")
	kafka_messaging.StoreMessage(ctx)
	log.Println("Kafka consumer started successfully")

	log.Println("Initializing API server on port 5000...")
	api_server := api.NewServer("5000")
	e, err := api_server.Start()
	if err != nil {
		log.Fatalf("Failed to start API server: %v", err)
	}
	log.Println("API server started successfully")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	log.Println("Service is running. Press Ctrl+C to shutdown...")

	<-quit
	log.Println("Shutdown signal received, initiating graceful shutdown...")

	shutDownCtx, shutDowncancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutDowncancel()

	if err := e.Shutdown(shutDownCtx); err != nil {
		log.Fatalf("Error during server shutdown: %v", err)
	}

	log.Println("Server shut down gracefully")
}
