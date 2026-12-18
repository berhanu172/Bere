package main

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

// MemberStore is the interface handlers depend on.
// Swap for a database/sql-backed implementation without touching handlers.
type MemberStore interface {
	Create(r RegisterRequest) Member
	Get(id string) (Member, error)
	List() []Member
}

type InMemoryMemberStore struct {
	mu      sync.RWMutex
	members map[string]Member
}

func NewMemberStore() *InMemoryMemberStore {
	return &InMemoryMemberStore{members: make(map[string]Member)}
}

func (s *InMemoryMemberStore) Create(r RegisterRequest) Member {
	s.mu.Lock()
	defer s.mu.Unlock()

	m := Member{
		ID:            newID(),
		FullName:      r.FullName,
		BaptismalName: r.BaptismalName,
		DOB:           r.DOB,
		Parish:        r.Parish,
		Phone:         r.Phone,
		Email:         r.Email,
		Gender:        r.Gender,
		RegisteredAt:  time.Now().UTC(),
	}
	s.members[m.ID] = m
	return m
}

func (s *InMemoryMemberStore) Get(id string) (Member, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	m, ok := s.members[id]
	if !ok {
		return Member{}, ErrNotFound
	}
	return m, nil
}

func (s *InMemoryMemberStore) List() []Member {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Member, 0, len(s.members))
	for _, m := range s.members {
		out = append(out, m)
	}
	return out
}

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
