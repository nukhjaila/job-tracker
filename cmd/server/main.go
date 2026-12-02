package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"job-tracker/internal/cache"
	"job-tracker/internal/handler"
	"job-tracker/internal/reminder"
	"job-tracker/internal/storage"

	"github.com/joho/godotenv"
)

func main() {

	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("Failed to load .env: %v", err)
		return
	}

	st, err := storage.New(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	var rc *cache.Cache
	if addr := os.Getenv("REDIS_ADDR"); addr != "" {
		rc, err = cache.New(context.Background(), addr)
		if err != nil {
			log.Printf("redis disabled: %v", err)
			rc = nil
		}
	}
	defer rc.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	reminder.Start(ctx, st, time.Minute, 24*time.Hour)

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "localhost:8081"
	}

	server := &http.Server{
		Addr:              addr,
		Handler:           handler.NewRouter(st, rc),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("Server running at %s", addr)

	go func() {
		if err := server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			log.Printf("Server error: %v", err)
			stop()
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Shutdown error: %v", err)
	}

}
