package store

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
)

type DiskStore struct {
	root string
}

func NewDiskStore(root string) *DiskStore {
	return &DiskStore{
		root: root,
	}
}
func (d *DiskStore) Put(r io.Reader) (hash string, size int64, err error) {
	tmpFile, err := os.CreateTemp(d.root, "upload-*.tmp")
	if err != nil {
		return "", 0, err
	}
	tmpPath := tmpFile.Name()

	defer func() {
		if err != nil {
			os.Remove(tmpPath)
		}
	}()

	// hasher + Tee Reader
	hasher := sha256.New()
	tr := io.TeeReader(r, hasher)

	size, err = io.Copy(tmpFile, tr)
	if err != nil {
		tmpFile.Close()
		return "", 0, err
	}

	if err = tmpFile.Close(); err != nil {
		return "", 0, err
	}

	hash = hex.EncodeToString(hasher.Sum(nil))

	dir := filepath.Join(d.root, hash[:2], hash[2:4])
	finalPath := filepath.Join(dir, hash)

	if _, statErr := os.Stat(finalPath); statErr == nil {
		os.Remove(tmpPath)
		return hash, size, nil
	}
	if err = os.MkdirAll(dir, 0o755); err != nil {
		return "", 0, err
	}
	if err = os.Rename(tmpPath, finalPath); err != nil {
		return "", 0, err
	}
	return hash, size, err
}
