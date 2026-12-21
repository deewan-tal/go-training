package main

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"

	"incident-service/internal/alarm"
	"incident-service/internal/auth"
	"incident-service/internal/middleware"
)

func main() {
	r := chi.NewRouter()

	r.Get("/health", healthHandler)

	r.Post("/auth/login", auth.Login)

	r.With(middleware.JWT).Get("/alarms/{id}", alarm.GetAlarm)

	fmt.Println("server running on :8080")

	err := http.ListenAndServe(":8080", r)
	if err != nil {
		panic(err)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("OK"))
}
