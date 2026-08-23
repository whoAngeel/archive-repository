package main

import (
	"os"

	"charm.land/log/v2"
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
		log.Fatal("error creating blob store root", "err", err)
	}

	diskStore := store.NewDiskStore(storeRoot)
	log.Info("disk store initialized", "path", storeRoot)

	metadataStore, err := metadata.NewStore(dbPath)
	if err != nil {
		log.Fatal("database not initialized", "err", err)
	}
	log.Info("metadata store initialized", "path", dbPath)

	svc := service.NewService(diskStore, metadataStore)
	h := handler.NewHandler(svc, maxUploadSize)

	r := gin.Default()
	r.POST("/uploads", h.Upload)

	log.Info("server starting", "addr", addr)

	if err := r.Run(addr); err != nil {
		log.Fatal("error starting server", "err", err)
	}
}
