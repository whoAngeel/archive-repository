package service

import (
	"io"

	"github.com/whoAngeel/archive-repository/internal/metadata"
	"github.com/whoAngeel/archive-repository/internal/store"
)

type Service struct {
	store    store.Store
	metadata *metadata.Store
}

func NewService(st store.Store, md *metadata.Store) *Service {
	return &Service{store: st, metadata: md}
}

func (s *Service) Upload(reader io.Reader, name string) (int64, error) {

	hash, size, err := s.store.Put(reader)
	if err != nil {
		return 0, err
	}

	fileId, err := s.metadata.RegisterUpload(hash, size, name)
	if err != nil {
		return 0, err
	}

	return fileId, nil
}

func (s *Service) Delete(fileId int64) error {
	shouldDeleted, hash, err := s.metadata.DeleteFile(fileId)
	if err != nil {
		return err
	}

	if shouldDeleted {
		err := s.store.Delete(hash)
		if err != nil {
			return err
		}
	}
	return nil
}
