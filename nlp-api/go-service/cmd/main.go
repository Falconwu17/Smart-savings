package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"Smart-savings/nlp-api/go-service/internal/routes"
)

func main() {
	port := os.Getenv("NLP_GO_PORT")
	if port == "" {
		port = "8091"
	}

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      routes.SetupRouter(),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf(" NLP Go Service running on :%s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf(" Server failed: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println(" Shutting down gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf(" Forced shutdown: %v", err)
	}

	log.Println(" Server stopped cleanly.")
}
