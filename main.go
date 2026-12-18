package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	store := NewMemberStore()
	handler := NewRegistrationHandler(store)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/register", handler.Register)
	mux.HandleFunc("GET /api/members", handler.List)
	mux.HandleFunc("GET /api/members/{id}", handler.Get)
	mux.HandleFunc("GET /api/health", handler.Health)

	limiter := NewRateLimiter(5, time.Second)
	var chained http.Handler = mux
	chained = limiter.Middleware(chained)
	chained = CORSMiddleware(chained)
	chained = LoggingMiddleware(chained)

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      chained,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Println("EOTC registration API listening on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("forced shutdown: %v", err)
	}
	log.Println("server stopped cleanly")
}
