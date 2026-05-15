package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"
	"udemy-marketplace/backend/internal/app"
	"udemy-marketplace/backend/internal/httpapi"
	"udemy-marketplace/backend/internal/payment"
	"udemy-marketplace/backend/internal/store/memory"
	"udemy-marketplace/backend/internal/store/postgres"
)

func main() {
	paymentProvider := payment.NewMockProvider()
	store, cleanup := buildStore()
	defer cleanup()

	service := app.NewService(store, paymentProvider)
	server := httpapi.New(service)

	if err := app.SeedDemoData(context.Background(), service); err != nil {
		log.Fatalf("seed data failed: %v", err)
	}

	port := env("HTTP_PORT", "8080")
	log.Printf("backend listening on :%s", port)
	if err := http.ListenAndServe(":"+port, server.Routes()); err != nil {
		log.Fatal(err)
	}
}

func buildStore() (app.Stores, func()) {
	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" {
		log.Println("using in-memory store")
		return memory.New(), func() {}
	}

	for i := range 10 {
		pgStore, err := postgres.New(context.Background(), dsn)
		if err == nil {
			if err := pgStore.EnsureSchema(context.Background()); err == nil {
				log.Println("using postgres store")
				return pgStore, pgStore.Close
			}
			log.Printf("postgres schema ensure attempt %d failed: %v", i+1, err)
			pgStore.Close()
		} else {
			log.Printf("postgres connect attempt %d failed: %v", i+1, err)
		}
		time.Sleep(2 * time.Second)
	}

	log.Println("using in-memory store fallback")
	return memory.New(), func() {}
}

func env(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
