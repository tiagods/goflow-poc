package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

type Response struct {
	Message     string `json:"message"`
	Environment string `json:"environment"`
	AppName     string `json:"app_name"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	environment := os.Getenv("ENVIRONMENT")
	if environment == "" {
		environment = "development"
	}

	appName := os.Getenv("APP_NAME")
	if appName == "" {
		appName = "goflow-poc"
	}

	response := Response{
		Message:     "Application is running on environment: " + environment,
		Environment: environment,
		AppName:     appName,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/health", healthHandler)

	log.Printf("Server starting on port %s...", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
