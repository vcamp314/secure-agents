package audit

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/vcamp314/secure-agents/backend/go-agent/internal/core"
)

// Entry is one append-only audit record.
type Entry struct {
	Timestamp time.Time   `json:"timestamp"`
	Event     string      `json:"event"`
	Role      string      `json:"role,omitempty"`
	Details   interface{} `json:"details,omitempty"`
}

// Sink appends inspectable agent I/O records.
type Sink interface {
	Record(event string, role string, details interface{}) error
	Entries() []Entry
}

// MemorySink is an in-memory audit sink for tests and dev.
type MemorySink struct {
	mu      sync.Mutex
	entries []Entry
}

func NewMemorySink() *MemorySink {
	return &MemorySink{}
}

func (s *MemorySink) Record(event string, role string, details interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries = append(s.entries, Entry{
		Timestamp: time.Now().UTC(),
		Event:     event,
		Role:      role,
		Details:   details,
	})
	return nil
}

func (s *MemorySink) Entries() []Entry {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Entry, len(s.entries))
	copy(out, s.entries)
	return out
}

// FileSink appends JSON lines to a file.
type FileSink struct {
	path string
	mu   sync.Mutex
}

func NewFileSink(path string) *FileSink {
	return &FileSink{path: path}
}

func (s *FileSink) Record(event string, role string, details interface{}) error {
	entry := Entry{
		Timestamp: time.Now().UTC(),
		Event:     event,
		Role:      role,
		Details:   details,
	}
	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("audit marshal: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := os.OpenFile(s.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("audit open: %w", err)
	}
	defer f.Close()
	if _, err := f.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("audit write: %w", err)
	}
	return nil
}

func (s *FileSink) Entries() []Entry {
	return nil
}

// RecordMessage records a structured message exchange.
func RecordMessage(sink Sink, msg core.Message) error {
	return sink.Record("message", msg.FromRole, msg)
}
