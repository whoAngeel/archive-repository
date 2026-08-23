package main

import (
	"flag"

	"charm.land/log/v2"
	"github.com/whoAngeel/archive-repository/internal/metadata"
	"github.com/whoAngeel/archive-repository/internal/service"
	"github.com/whoAngeel/archive-repository/internal/store"
)

func main() {
	dryRun := flag.Bool("dry-run", true, "if true, only report - dont delete orphan blobs")
	flag.Parse()

	storeRoot := "./data/blobs"
	dbPath := "./data/metadata.db"

	diskStore := store.NewDiskStore(storeRoot)
	metadataStore, err := metadata.NewStore(dbPath)

	if err != nil {
		log.Fatal("database not initialized", "err", err)
	}

	log.Info("running garbage collection", "dry_run", *dryRun)

	report, err := service.RunGC(diskStore, metadataStore, *dryRun)
	if err != nil {
		log.Fatal("gc failed", "err", err)
	}

	log.Info("orphan blobs (disk, not in db)", "count", len(report.Orphans))
	for _, h := range report.Orphans {
		log.Debug("orphan", "hash", h)
	}

	log.Warn("missing blobs (db, not on disk)", "count", len(report.Missing))
	for _, h := range report.Missing {
		log.Debug("missing", "hash", h)
	}

	if !*dryRun {
		log.Info("deleted orphan blobs", "count", len(report.Deleted))
	}
}
