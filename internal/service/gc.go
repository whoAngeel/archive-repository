package service

import (
	"github.com/whoAngeel/archive-repository/internal/metadata"
	"github.com/whoAngeel/archive-repository/internal/store"
)

type GCReport struct {
	Orphans []string
	Missing []string
	Deleted []string // only dryrun == false
}

func RunGC(st store.Store, md *metadata.Store, dryRun bool) (*GCReport, error) {
	onDisk, err := st.List()
	if err != nil {
		return nil, err
	}

	inDb, err := md.ListHashes()
	if err != nil {
		return nil, err
	}

	dbSet := make(map[string]bool)
	for _, h := range inDb {
		dbSet[h] = true
	}

	diskSet := make(map[string]bool)
	for _, h := range onDisk {
		diskSet[h] = true
	}

	report := &GCReport{}

	for _, h := range onDisk {
		if _, ok := dbSet[h]; !ok {
			report.Orphans = append(report.Orphans, h)
		}
	}

	for _, h := range inDb {
		if _, ok := diskSet[h]; !ok {
			report.Missing = append(report.Missing, h)
		}
	}

	if !dryRun {
		for _, h := range report.Orphans {
			if err := st.Delete(h); err != nil {
				return report, err
			}
			report.Deleted = append(report.Deleted, h)
		}
	}
	return report, nil
}
