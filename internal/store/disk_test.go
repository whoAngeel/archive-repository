package store

import (
	"io"
	"strings"
	"testing"
)

func TestPutDedup(t *testing.T) {
	dir := t.TempDir()

	s := NewDiskStore(dir)
	hash1, _, err := s.Put(strings.NewReader("hola mundo"))
	if err != nil {
		t.Fatalf("Primer put fallo: %v", err)
	}

	hash2, _, err := s.Put(strings.NewReader("hola mundo"))
	if err != nil {
		t.Fatalf("Secont put failed: %v", err)
	}

	if hash1 != hash2 {
		t.Fatalf("hashes doesn't match: %s vs %s", hash1, hash2)
	}
}

func TestGet(t *testing.T) {

	dir := t.TempDir()

	s := NewDiskStore(dir)
	hash, _, err := s.Put(strings.NewReader("hola mundo"))
	if err != nil {
		t.Fatalf("Put fallo: %v", err)
	}

	r, err := s.Get(hash)
	if err != nil {
		t.Fatalf("Get fallo: %v", err)
	}
	defer r.Close()

	data, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("Read all: %v", err)
	}

	if string(data) != "hola mundo" {
		t.Errorf("contenido incorrecto: %q", string(data))
	}

}

func TestExists(t *testing.T) {
	dir := t.TempDir()
	s := NewDiskStore(dir)

	hash, _, err := s.Put(strings.NewReader("otro contenido"))
	if err != nil {
		t.Fatalf("Put falló: %v", err)
	}

	ok, err := s.Exists(hash)
	if err != nil || !ok {
		t.Errorf("Exists debería ser true, got %v, err %v", ok, err)
	}

	ok, err = s.Exists("hashquenoexiste0000")
	if err != nil || ok {
		t.Errorf("Exists debería ser false para hash inexistente, got %v, err %v", ok,
			err)
	}
}

func TestDelete(t *testing.T) {
	dir := t.TempDir()
	s := NewDiskStore(dir)

	hash, _, err := s.Put(strings.NewReader("para borrar"))
	if err != nil {
		t.Fatalf("Put falló: %v", err)
	}

	if err := s.Delete(hash); err != nil {
		t.Fatalf("Delete falló: %v", err)
	}

	ok, _ := s.Exists(hash)
	if ok {
		t.Errorf("Exists debería ser false después de Delete")
	}

	if _, err := s.Get(hash); err == nil {
		t.Errorf("Get debería fallar después de Delete")
	}
}
