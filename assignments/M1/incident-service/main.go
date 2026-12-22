package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	"incident-service/database"
	"incident-service/internal/alarm"
	"incident-service/internal/auth"
	"incident-service/internal/middleware"
)

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logging)

	ctx := context.Background()

	databaseURL := "postgres://incident:secret@localhost:5432/incident_db?sslmode=disable"

	pool, err := database.NewPostgresPool(ctx, databaseURL)
	if err != nil {
		log.Fatal(err)
	}

	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatal(err)
	}

	log.Println("connected to PostgreSQL")

	r.Get("/health", healthHandler)

	r.Post("/auth/login", auth.Login)

	// Repository
	alarmRepository := alarm.NewInMemoryRepository()

	// Service
	alarmService := alarm.NewService(alarmRepository)

	// Handler
	alarmHandler := alarm.NewHandler(alarmService)

	r.With(middleware.JWT).
		Get("/alarms/{id}", alarmHandler.GetAlarm)

	fmt.Println("server running on :8080")

	perr := http.ListenAndServe(":8080", r)
	if perr != nil {
		panic(perr)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("OK"))
}
