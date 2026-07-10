package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type greetingResponse struct {
	Message string `json:"message"`
}

func greetingHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	name := r.URL.Query().Get("name")
	var message string
	if name == "" {
		message = "Hello, World!"
	} else {
		message = fmt.Sprintf("Hello, %s!", name)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(greetingResponse{Message: message})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/greeting", greetingHandler)
	mux.HandleFunc("/health", healthHandler)

	http.ListenAndServe(":9090", mux)
}
