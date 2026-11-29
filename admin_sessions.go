package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

type adminSessionStore interface {
	create(context.Context, string, time.Time) error
	valid(context.Context, string) (bool, error)
	delete(context.Context, string) error
}

type postgresAdminSessionStore struct {
	db *sql.DB
}

type unavailableAdminSessionStore struct{}

var adminSessions adminSessionStore = unavailableAdminSessionStore{}

func initializeAdminSessionStore(database *sql.DB) error {
	if database == nil {
		return errors.New("database is not initialized")
	}

	statements := []string{
		`CREATE TABLE IF NOT EXISTS admin_sessions (
			token_hash TEXT PRIMARY KEY,
			expires_at TIMESTAMPTZ NOT NULL,
			csrf_token TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE INDEX IF NOT EXISTS admin_sessions_expiry_idx
			ON admin_sessions (expires_at)`,
	}
	for _, statement := range statements {
		if _, err := database.ExecContext(context.Background(), statement); err != nil {
			return fmt.Errorf("initialize admin session store: %w", err)
		}
	}

	adminSessions = postgresAdminSessionStore{db: database}
	return nil
}

func (s postgresAdminSessionStore) create(ctx context.Context, token string, expiresAt time.Time) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM admin_sessions WHERE expires_at <= CURRENT_TIMESTAMP`); err != nil {
		return fmt.Errorf("remove expired admin sessions: %w", err)
	}
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO admin_sessions (token_hash, expires_at, csrf_token) VALUES ($1, $2, $3)`,
		hashAdminSessionToken(token), expiresAt, ""); err != nil {
		return fmt.Errorf("save admin session: %w", err)
	}
	return nil
}

func (s postgresAdminSessionStore) valid(ctx context.Context, token string) (bool, error) {
	var valid bool
	err := s.db.QueryRowContext(ctx,
		`SELECT expires_at > CURRENT_TIMESTAMP FROM admin_sessions WHERE token_hash = $1`,
		hashAdminSessionToken(token)).Scan(&valid)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check admin session: %w", err)
	}
	if !valid {
		if err := s.delete(ctx, token); err != nil {
			return false, err
		}
	}
	return valid, nil
}

func (s postgresAdminSessionStore) delete(ctx context.Context, token string) error {
	if _, err := s.db.ExecContext(ctx,
		`DELETE FROM admin_sessions WHERE token_hash = $1`,
		hashAdminSessionToken(token)); err != nil {
		return fmt.Errorf("delete admin session: %w", err)
	}
	return nil
}

func hashAdminSessionToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (unavailableAdminSessionStore) create(context.Context, string, time.Time) error {
	return errors.New("admin session store is unavailable")
}

func (unavailableAdminSessionStore) valid(context.Context, string) (bool, error) {
	return false, errors.New("admin session store is unavailable")
}

func (unavailableAdminSessionStore) delete(context.Context, string) error {
	return errors.New("admin session store is unavailable")
}
