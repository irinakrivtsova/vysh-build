package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/irinakrivtsova/vysh-build/internal/fileanalysis/httpapi"
	"github.com/irinakrivtsova/vysh-build/internal/fileanalysis/service"
	"github.com/irinakrivtsova/vysh-build/internal/fileanalysis/storage"
	"github.com/irinakrivtsova/vysh-build/internal/fileanalysis/storeclient"
)

const serverAddr = ":8082"

func main() {
	storeURL := os.Getenv("STORE_URL")
	if storeURL == "" {
		storeURL = "http://localhost:8081"
	}
	repository, err := storage.New("reports")
	if err != nil {
		log.Fatal(err)
	}

	store := storeclient.New(storeURL, &http.Client{Timeout: 5 * time.Second})
	analysis := service.New(repository, store)
	log.Fatal(http.ListenAndServe(serverAddr, httpapi.New(analysis)))
}
