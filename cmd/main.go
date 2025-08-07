package main

import (
	"log"
	"net/http"

	"06.08.25/archiver/internal/repository"
	"06.08.25/archiver/internal/service"
	"06.08.25/archiver/internal/transport"
)

func main() {
	repo := repository.NewArchiveRepository()
	archiveService := service.NewArchive(repo)
	handler := transport.NewHandler(archiveService)
	router := handler.InitRouter()

	log.Println("Server starting on :8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
