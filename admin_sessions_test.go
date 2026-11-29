package main

import (
	"context"
	"sync"
	"testing"
	"time"
)

type memoryAdminSessionState struct {
	sync.Mutex
	expiries map[string]time.Time
}

type memoryAdminSessionStore struct {
	state *memoryAdminSessionState
}

func installMemoryAdminSessionStore(t *testing.T) *memoryAdminSessionStore {
	t.Helper()

	previous := adminSessions
	store := &memoryAdminSessionStore{state: &memoryAdminSessionState{expiries: make(map[string]time.Time)}}
	adminSessions = store
	t.Cleanup(func() { adminSessions = previous })
	return store
}

func seedAdminSessionForTest(t *testing.T, token string) *memoryAdminSessionStore {
	t.Helper()

	store := installMemoryAdminSessionStore(t)
	if err := store.create(context.Background(), token, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	return store
}

func (s *memoryAdminSessionStore) anotherInstance() *memoryAdminSessionStore {
	return &memoryAdminSessionStore{state: s.state}
}

func (s *memoryAdminSessionStore) create(ctx context.Context, token string, expiresAt time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.state.Lock()
	defer s.state.Unlock()
	s.state.expiries[token] = expiresAt
	return nil
}

func (s *memoryAdminSessionStore) valid(ctx context.Context, token string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	s.state.Lock()
	defer s.state.Unlock()
	expiresAt, ok := s.state.expiries[token]
	if !ok {
		return false, nil
	}
	if !time.Now().Before(expiresAt) {
		delete(s.state.expiries, token)
		return false, nil
	}
	return true, nil
}

func (s *memoryAdminSessionStore) delete(ctx context.Context, token string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.state.Lock()
	defer s.state.Unlock()
	delete(s.state.expiries, token)
	return nil
}
