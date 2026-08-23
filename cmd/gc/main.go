package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/whoAngeel/archive-repository/internal/metadata"
	"github.com/whoAngeel/archive-repository/internal/service"
	"github.com/whoAngeel/archive-repository/internal/store"
)

func main() {
	dryRun := flag.Bool("dry-run", true, "if true, only report - dont delete orbhan blobs")
	flag.Parse()

	storeRoot := "./data/blobs"
	dbPath := "./data/metadata.db"

	diskStore := store.NewDiskStore(storeRoot)
	metadataStore, err := metadata.NewStore(dbPath)

	if err != nil {
		log.Fatalf("database not initialized: %v", err)
	}

	report, err := service.RunGC(diskStore, metadataStore, *dryRun)
	if err != nil {
		log.Fatalf("gc failed: %v", err)
	}

	fmt.Printf("orphan blobs (disk, not in db):   %d \n", len(report.Orphans))
	for _, h := range report.Orphans {
		fmt.Println("  ", h)
	}

	fmt.Printf("missing blobs (db, not on disk): %d\n", len(report.Missing))
	for _, h := range report.Missing {
		fmt.Println("  ", h)
	}

	if !*dryRun {
		fmt.Printf("deleted: %d\n", len(report.Deleted))
	}
}
