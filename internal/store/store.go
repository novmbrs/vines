package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/novmbrs/vines/internal/domain"
	_ "modernc.org/sqlite"
)

// Store persists domain mappings in SQLite.
type Store struct {
	db *sql.DB
}

// Open opens path, configures SQLite, and applies the schema.
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(1)

	store := &Store{db: db}
	if err := store.migrate(context.Background()); err != nil {
		db.Close()
		return nil, err
	}
	return store, nil
}

// Close closes the underlying database.
func (s *Store) Close() error {
	return s.db.Close()
}

// Create inserts a domain mapping.
func (s *Store) Create(ctx context.Context, mapping domain.Mapping) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO mappings (hostname, destination, status_code, enabled)
		VALUES (?, ?, ?, ?)`,
		mapping.Hostname, mapping.Destination, mapping.StatusCode, mapping.Enabled,
	)
	if err != nil {
		return fmt.Errorf("create mapping: %w", err)
	}
	return nil
}

// Get returns the mapping for an exact normalized hostname.
func (s *Store) Get(ctx context.Context, hostname string) (domain.Mapping, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT hostname, destination, status_code, enabled, created_at, updated_at
		FROM mappings WHERE hostname = ?`, hostname)
	return scanMapping(row)
}

// List returns every mapping ordered by hostname.
func (s *Store) List(ctx context.Context) ([]domain.Mapping, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT hostname, destination, status_code, enabled, created_at, updated_at
		FROM mappings ORDER BY hostname`)
	if err != nil {
		return nil, fmt.Errorf("list mappings: %w", err)
	}
	defer rows.Close()

	var mappings []domain.Mapping
	for rows.Next() {
		mapping, err := scanMapping(rows)
		if err != nil {
			return nil, err
		}
		mappings = append(mappings, mapping)
	}
	return mappings, rows.Err()
}

// Update replaces the mutable values of an existing mapping.
func (s *Store) Update(ctx context.Context, mapping domain.Mapping) error {
	result, err := s.db.ExecContext(ctx, `
		UPDATE mappings
		SET destination = ?, status_code = ?, enabled = ?, updated_at = CURRENT_TIMESTAMP
		WHERE hostname = ?`,
		mapping.Destination, mapping.StatusCode, mapping.Enabled, mapping.Hostname,
	)
	if err != nil {
		return fmt.Errorf("update mapping: %w", err)
	}
	return requireChanged(result)
}

// Delete removes a mapping by hostname.
func (s *Store) Delete(ctx context.Context, hostname string) error {
	result, err := s.db.ExecContext(ctx, "DELETE FROM mappings WHERE hostname = ?", hostname)
	if err != nil {
		return fmt.Errorf("delete mapping: %w", err)
	}
	return requireChanged(result)
}

func (s *Store) migrate(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
		PRAGMA journal_mode = WAL;
		PRAGMA busy_timeout = 5000;
		CREATE TABLE IF NOT EXISTS mappings (
			hostname TEXT PRIMARY KEY,
			destination TEXT NOT NULL,
			status_code INTEGER NOT NULL DEFAULT 302 CHECK (status_code IN (301, 302)),
			enabled INTEGER NOT NULL DEFAULT 1,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`)
	if err != nil {
		return fmt.Errorf("migrate database: %w", err)
	}
	return nil
}

type scanner interface {
	Scan(...any) error
}

func scanMapping(row scanner) (domain.Mapping, error) {
	var mapping domain.Mapping
	var createdAt, updatedAt string
	if err := row.Scan(
		&mapping.Hostname,
		&mapping.Destination,
		&mapping.StatusCode,
		&mapping.Enabled,
		&createdAt,
		&updatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Mapping{}, domain.ErrNotFound
		}
		return domain.Mapping{}, fmt.Errorf("scan mapping: %w", err)
	}
	var err error
	mapping.CreatedAt, err = parseTime(createdAt)
	if err != nil {
		return domain.Mapping{}, err
	}
	mapping.UpdatedAt, err = parseTime(updatedAt)
	return mapping, err
}

func parseTime(value string) (time.Time, error) {
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02 15:04:05"} {
		parsed, err := time.Parse(layout, value)
		if err == nil {
			return parsed.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("parse database time %q", value)
}

func requireChanged(result sql.Result) error {
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read affected rows: %w", err)
	}
	if changed == 0 {
		return domain.ErrNotFound
	}
	return nil
}
