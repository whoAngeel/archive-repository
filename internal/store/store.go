package store

import "io"

type Store interface {
	Put(io.Reader) (hash string, size int64, err error)
	Get(hash string) (io.ReadCloser, error)
	Delete(hash string) error
	Exists(hash string) (bool, error)
	List() ([]string, error)
}
