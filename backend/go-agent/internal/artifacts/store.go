package artifacts

import (
	"fmt"
	"sync"
	"time"

	"github.com/vcamp314/secure-agents/backend/go-agent/internal/core"
)

// StoredArtifact holds raw untrusted content isolated from control-plane instructions.
type StoredArtifact struct {
	ID      string
	Kind    string
	Summary string
	Raw     string
}

// Store exposes artifact ID + safe summary only to callers outside the store.
type Store interface {
	Put(kind, summary, raw string) (core.ArtifactRef, error)
	GetRef(id string) (core.ArtifactRef, error)
	GetRaw(id string) (string, error)
}

// MemoryStore is an in-process artifact store for MVP/dev.
type MemoryStore struct {
	mu        sync.RWMutex
	artifacts map[string]StoredArtifact
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{artifacts: make(map[string]StoredArtifact)}
}

func (s *MemoryStore) Put(kind, summary, raw string) (core.ArtifactRef, error) {
	if summary == "" {
		return core.ArtifactRef{}, fmt.Errorf("artifacts: summary required")
	}
	id := fmt.Sprintf("art-%d", time.Now().UnixNano())
	s.mu.Lock()
	s.artifacts[id] = StoredArtifact{ID: id, Kind: kind, Summary: summary, Raw: raw}
	s.mu.Unlock()
	return core.ArtifactRef{ID: id, Summary: summary, Kind: kind}, nil
}

func (s *MemoryStore) GetRef(id string) (core.ArtifactRef, error) {
	s.mu.RLock()
	a, ok := s.artifacts[id]
	s.mu.RUnlock()
	if !ok {
		return core.ArtifactRef{}, fmt.Errorf("artifacts: not found %q", id)
	}
	return core.ArtifactRef{ID: a.ID, Summary: a.Summary, Kind: a.Kind}, nil
}

func (s *MemoryStore) GetRaw(id string) (string, error) {
	s.mu.RLock()
	a, ok := s.artifacts[id]
	s.mu.RUnlock()
	if !ok {
		return "", fmt.Errorf("artifacts: not found %q", id)
	}
	return a.Raw, nil
}
