package main

import (
	"log"
	"net/http"

	"github.com/irinakrivtsova/vysh-build/internal/filestore/httpapi"
	"github.com/irinakrivtsova/vysh-build/internal/filestore/service"
	"github.com/irinakrivtsova/vysh-build/internal/filestore/storage"
)

const (
	artifactsDir   = "artifacts"
	submissionsDir = "submissions"
	serverAddr     = ":8081"
)

func main() {
	repository, err := storage.New(artifactsDir, submissionsDir)
	if err != nil {
		log.Fatal(err)
	}

	store := service.New(repository)
	log.Fatal(http.ListenAndServe(serverAddr, httpapi.New(store)))
}
