package metadata

import (
	"path/filepath"
	"testing"
)

func newTestStore(t *testing.T) *Store {
	dir := t.TempDir()
	s, err := NewStore(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	return s
}

func TestRegisterUpload_SameHashIncrementsRefcount(t *testing.T) {
	s := newTestStore(t)

	id1, err := s.RegisterUpload("abc123", 100, "foto1.jpg")
	if err != nil {
		t.Fatalf("first register: %v", err)
	}

	id2, err := s.RegisterUpload("abc123", 100, "foto2.jpg")
	if err != nil {
		t.Fatalf("second register: %v", err)
	}

	if id1 == id2 {
		t.Errorf("fileIds must be not equals, both gets %d", id1)
	}

	var refcount int64
	err = s.db.QueryRow("SELECT refcount FROM objects WHERE hash = ?", "abc123").Scan(&refcount)
	if err != nil {
		t.Fatalf("QueryRow failed: %v", err)
	}
	if refcount != 2 {
		t.Errorf("refcount waited 2, got %d", refcount)
	}

}

func TestDeleteFile_DoesNotAffectOtherReference(t *testing.T) {
	s := newTestStore(t)

	id1, _ := s.RegisterUpload("xcd134", 50, "a.text")
	id2, _ := s.RegisterUpload("xcd134", 50, "b.text")

	shouldDelete, hash, err := s.DeleteFile(id1)
	if err != nil {
		t.Fatalf("Delete File: %v", err)
	}
	if shouldDelete {
		t.Errorf("blobshould be deleted must be false")
	}
	if hash != "xcd134" {
		t.Errorf("incorrect hash: %s", hash)
	}

	var name string
	err = s.db.QueryRow("SELECT original_name FROM files WHERE id = ?", id2).Scan(&name)
	if err != nil {
		t.Errorf("id2 must stay in files: %v", err)
	}
}

func TestDeleteFile_LastReferenceMarksForDeletion(t *testing.T) {
	s := newTestStore(t)

	id, _ := s.RegisterUpload("solo134", 10, "unique.txt")
	shouldDelete, _, err := s.DeleteFile(id)
	if err != nil {
		t.Fatalf("Delete File: %v", err)
	}

	if !shouldDelete {
		t.Errorf("shouldDelete must be true, it was the last reference")
	}
}
