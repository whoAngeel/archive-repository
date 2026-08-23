package metadata

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

const schema = `
 CREATE TABLE IF NOT EXISTS objects (
      hash TEXT PRIMARY KEY,
      size INTEGER NOT NULL,
      refcount INTEGER NOT NULL DEFAULT 0,
      created_at DATETIME NOT NULL
  );

  CREATE TABLE IF NOT EXISTS files (
      id INTEGER PRIMARY KEY AUTOINCREMENT,
      original_name TEXT NOT NULL,
      hash TEXT NOT NULL REFERENCES objects(hash),
      uploaded_at DATETIME NOT NULL
  );
`

type Store struct {
	db *sql.DB
}

func NewStore(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		db.Close()
		return nil, err
	}

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}

	return &Store{db: db}, nil
}

func (s *Store) RegisterUpload(hash string, size int64, name string) (fileId int64, err error) {
	ctx := context.Background()
	now := time.Now()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	const upsertQuery = `
          INSERT INTO objects (hash, size, refcount, created_at)
          VALUES (?, ?, 1, ?)
          ON CONFLICT(hash) DO UPDATE SET refcount = refcount + 1
      `
	if _, err := tx.ExecContext(ctx, upsertQuery, hash, size, now); err != nil {
		return 0, err
	}

	const insertFileQuery = `
          INSERT INTO files (original_name, hash, uploaded_at)
          VALUES (?, ?, ?)
      `
	result, err := tx.ExecContext(ctx, insertFileQuery, name, hash, now)
	if err != nil {
		return 0, err
	}

	fileId, err = result.LastInsertId()
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return fileId, nil

}

func (s *Store) DeleteFile(fileID int64) (blobShouldBeDeleted bool, hash string, err error) {
	ctx := context.Background()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, "", err
	}
	defer tx.Rollback()
	row := tx.QueryRowContext(ctx, "SELECT hash FROM files WHERE id = ?", fileID)
	err = row.Scan(&hash)
	if err == sql.ErrNoRows {
		return false, "", fmt.Errorf("file not exists")
	}
	if err != nil {
		return false, "", err
	}

	_, err = tx.ExecContext(ctx, "DELETE FROM files WHERE id = ?", fileID)
	if err != nil {
		return false, "", err
	}

	_, err = tx.ExecContext(ctx, "UPDATE objects SET refcount = refcount - 1 WHERE hash = ?", hash)
	if err != nil {
		return false, "", err
	}

	row2 := tx.QueryRowContext(ctx, "SELECT refcount FROM objects WHERE hash = ?", hash)

	var refcount int64
	if err := row2.Scan(&refcount); err != nil {
		return false, "", err
	}

	if err := tx.Commit(); err != nil {
		return false, "", err
	}

	blobShouldBeDeleted = refcount == 0

	return blobShouldBeDeleted, hash, nil

}

func (s *Store) ListHashes() ([]string, error) {
	ctx := context.Background()

	rows, err := s.db.QueryContext(ctx, "SELECT hash from objects")
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	hashes := make([]string, 0)

	for rows.Next() {
		var hash string
		if err := rows.Scan(&hash); err != nil {
			return nil, err
		}
		hashes = append(hashes, hash)
	}

	return hashes, nil
}
