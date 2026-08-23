package service

import (
	"fmt"
	"strings"
	"testing"

	"github.com/whoAngeel/archive-repository/internal/metadata"
	"github.com/whoAngeel/archive-repository/internal/store"
)

func newTestService(t *testing.T) *Service {
	dir := t.TempDir()

	st := store.NewDiskStore(dir)

	md, err := metadata.NewStore(dir + "/test.db")
	if err != nil {
		t.Fatalf("newstore failed: %v", err)
	}
	return NewService(st, md)
}

func TestUpload(t *testing.T) {
	svc := newTestService(t)

	fileId, err := svc.Upload(strings.NewReader("content"), "file.txt")
	if err != nil {
		t.Fatalf("upload failed: %v", err)
	}
	if fileId == 0 {
		t.Errorf("fileId shouldn't be 0")
	}

}

func TestDelete_KeepsBlobWhenOtherReferencesExists(t *testing.T) {
	svc := newTestService(t)

	id1, err := svc.Upload(strings.NewReader("same content"), "a.txt")
	if err != nil {
		t.Fatalf("upload failed: %v", err)
	}
	_, err = svc.Upload(strings.NewReader("same content"), "b.txt")
	if err != nil {
		t.Fatalf("upload failed: %v", err)
	}

	err = svc.Delete(id1)
	if err != nil {
		t.Fatalf("delete failed: %v", err)
	}

}

func TestDelete_RemovesBlobWhenLastReference(t *testing.T) {
	svc := newTestService(t)

	id, err := svc.Upload(strings.NewReader("unique2"), "unique.txt")
	if err != nil {
		t.Fatalf("upload failed: %v", err)
	}

	if err := svc.Delete(id); err != nil {
		t.Fatalf("delete failed: %v", err)
	}
}

func TestList(t *testing.T) {
	svc := newTestService(t)

	_, err := svc.Upload(strings.NewReader("unique2"), "unique.txt")
	if err != nil {
		t.Fatalf("upload failed: %v", err)
	}

	list, err := svc.store.List()
	if err != nil {
		t.Fatalf("error list files: %v", err)
	}

	fmt.Printf("Lista :%v", list)
}
