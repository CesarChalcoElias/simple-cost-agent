package session

import (
	"errors"
	"slices"
	"strings"
	"sync"
)

var ErrEmptySessionID = errors.New("session ID must not be empty")

type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

type Message struct {
	Role    Role
	Content string
}

type MemoryStore struct {
	mu       sync.RWMutex
	sessions map[string][]Message
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		sessions: make(map[string][]Message),
	}
}

func (ms *MemoryStore) Append(sessionID string, msg Message) error {
	if strings.TrimSpace(sessionID) == "" {
		return ErrEmptySessionID
	}
	ms.mu.Lock()
	defer ms.mu.Unlock()

	ms.sessions[sessionID] = append(ms.sessions[sessionID], msg)
	return nil
}

func (ms *MemoryStore) History(sessionID string) []Message {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	return slices.Clone(ms.sessions[sessionID])
}
