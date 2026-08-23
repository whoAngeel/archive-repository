package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/whoAngeel/archive-repository/internal/handler"
	"github.com/whoAngeel/archive-repository/internal/metadata"
	"github.com/whoAngeel/archive-repository/internal/service"
	"github.com/whoAngeel/archive-repository/internal/store"
)

func main() {
	storeRoot := "./data/blobs"
	dbPath := "./data/metadata.db"
	addr := ":4001"
	maxUploadSize := 50 * 1024 * 1024

	if err := os.MkdirAll(storeRoot, 0o755); err != nil {
		log.Fatalf("error creating blob store root: %v", err)
	}

	diskStore := store.NewDiskStore(storeRoot)

	metadataStore, err := metadata.NewStore(dbPath)
	if err != nil {
		log.Fatalf("database not initialized: %v", err)
	}

	svc := service.NewService(diskStore, metadataStore)
	h := handler.NewHandler(svc, maxUploadSize)

	r := gin.Default()
	r.POST("/uploads", h.Upload)

	log.Printf("server started on %s", addr)

	if err := r.Run(addr); err != nil {
		log.Fatalf("error  starting server: %v", err)
	}

}
