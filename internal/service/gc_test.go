package service

import (
	"strings"
	"testing"
)

func TestRunGC_DetectsOrphanBlob(t *testing.T) {
	svc := newTestService(t)

	hash, _, err := svc.store.Put(strings.NewReader("orphan content"))
	if err != nil {
		t.Fatalf("put failed: %v", err)
	}

	report, err := RunGC(svc.store, svc.metadata, true)
	if err != nil {
		t.Fatalf("rungc failed: %v", err)
	}

	if len(report.Orphans) != 1 || report.Orphans[0] != hash {
		t.Errorf("expected orphan %s, got %v", hash, report.Orphans)
	}
	if len(report.Missing) != 0 {
		t.Errorf("expected no missing, got %v", report.Missing)
	}
}

func TestRunGC_DetectsMissingBlob(t *testing.T) {
	svc := newTestService(t)

	fileId, err := svc.Upload(strings.NewReader("will vanish"), "a.txt")
	if err != nil {
		t.Fatalf("upload failed: %v", err)
	}

	hashes, err := svc.metadata.ListHashes()
	if err != nil {
		t.Fatalf("listhashes failed: %v", err)
	}
	if len(hashes) != 1 {
		t.Fatalf("expected 1 hash in db, got %d", len(hashes))
	}
	hash := hashes[0]

	if err := svc.store.Delete(hash); err != nil {
		t.Fatalf("delete from store failed: %v", err)
	}

	report, err := RunGC(svc.store, svc.metadata, true)
	if err != nil {
		t.Fatalf("rungc failed: %v", err)
	}

	if len(report.Missing) != 1 || report.Missing[0] != hash {
		t.Errorf("expected missing %s, got %v", hash, report.Missing)
	}
	if len(report.Orphans) != 0 {
		t.Errorf("expected no orphans, got %v", report.Orphans)
	}

	_ = fileId
}

func TestRunGC_DeletesOrphansWhenNotDryRun(t *testing.T) {
	svc := newTestService(t)

	hash, _, err := svc.store.Put(strings.NewReader("delete me"))
	if err != nil {
		t.Fatalf("put failed: %v", err)
	}

	report, err := RunGC(svc.store, svc.metadata, false)
	if err != nil {
		t.Fatalf("rungc failed: %v", err)
	}

	if len(report.Deleted) != 1 || report.Deleted[0] != hash {
		t.Errorf("expected deleted %s, got %v", hash, report.Deleted)
	}

	exists, err := svc.store.Exists(hash)
	if err != nil {
		t.Fatalf("exists failed: %v", err)
	}
	if exists {
		t.Errorf("expected blob to be gone after non-dry-run gc")
	}
}
