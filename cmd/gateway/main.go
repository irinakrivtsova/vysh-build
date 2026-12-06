package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/irinakrivtsova/vysh-build/internal/gateway/clients"
	"github.com/irinakrivtsova/vysh-build/internal/gateway/httpapi"
	"github.com/irinakrivtsova/vysh-build/internal/gateway/service"
)

const serverAddr = ":8080"

func main() {
	storeURL := os.Getenv("STORE_URL")
	if storeURL == "" {
		storeURL = "http://localhost:8081"
	}
	analysisURL := os.Getenv("ANALYSIS_URL")
	if analysisURL == "" {
		analysisURL = "http://localhost:8082"
	}

	store := clients.NewStore(storeURL, &http.Client{Timeout: 5 * time.Second})
	analysis := clients.NewAnalysis(analysisURL, &http.Client{Timeout: 10 * time.Second})
	gateway := service.New(store, analysis)
	log.Fatal(http.ListenAndServe(serverAddr, httpapi.New(gateway)))
}
