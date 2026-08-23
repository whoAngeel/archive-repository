package store

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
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

func (d *DiskStore) Get(hash string) (io.ReadCloser, error) {
	path := d.pathFor(hash)
	return os.Open(path)
}

func (d *DiskStore) Delete(hash string) error {
	path := d.pathFor(hash)
	return os.Remove(path)
}

func (d *DiskStore) Exists(hash string) (bool, error) {
	path := d.pathFor(hash)
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	} else if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	} else {
		return false, err
	}
}

func (d *DiskStore) List() ([]string, error) {
	var hashes []string
	err := filepath.WalkDir(d.root, func(path string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() {
			return nil
		}
		if len(e.Name()) != 64 {
			return nil
		}
		hashes = append(hashes, e.Name())
		return nil

	})

	if err != nil {
		return nil, err
	}

	return hashes, nil

}

func (d *DiskStore) pathFor(hash string) string {
	return filepath.Join(d.root, hash[:2], hash[2:4], hash)
}
