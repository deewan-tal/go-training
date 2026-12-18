package main

import (
	"fmt"
	"net/http"

	"incident-service/internal/alarm"

	"github.com/go-chi/chi/v5"
)

func main() {
	r := chi.NewRouter()

	r.Get("/health", healthHandler)

	r.Get("/alarms/{id}", alarm.GetAlarm)
	r.Post("/alarms", alarm.CreateAlarm)

	fmt.Println("server running on :8080")

	err := http.ListenAndServe(":8080", r)
	if err != nil {
		panic(err)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "OK")
}
