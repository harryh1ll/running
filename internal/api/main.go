package api

import (
	"encoding/json"
	"net/http"

	"log/slog"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type WelcomeRequest struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type WelcomeResponse struct {
	Message string `json:"message"`
}

func Server() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Get("/", welcome_handler)
	r.Post("/", welcome_handler_post)

	var url string = "127.0.0.1:3000"
	slog.Info(url)
	http.ListenAndServe(url, r)
}

func welcome_handler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome!"))
}

func welcome_handler_post(w http.ResponseWriter, r *http.Request) {
	var req WelcomeRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Create a response
	resp := WelcomeResponse{
		Message: "Hello " + req.Name,
	}

	// Encode response as JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
