package session

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
)

func TestMemoryStore_AppendAndHistory(t *testing.T) {
	store := NewMemoryStore()

	if got := store.History("missing"); len(got) != 0 {
		t.Fatalf("History(missing) = %v; want empty", got)
	}

	turns := []Message{
		{Role: RoleUser, Content: "Hi!"},
		{Role: RoleAssistant, Content: "How can I help?"},
	}
	for _, msg := range turns {
		if err := store.Append("chat-1", msg); err != nil {
			t.Fatalf("Append(chat-1) unexpected error: %v", err)
		}
	}

	if err := store.Append("chat-2", Message{Role: RoleUser, Content: "Other session"}); err != nil {
		t.Fatalf("Append(chat-2) unexpected error: %v", err)
	}

	got := store.History("chat-1")
	if !slices.Equal(got, turns) {
		t.Errorf("History(chat-1) = %+v; want %+v", got, turns)
	}

	gotOther := store.History("chat-2")
	if len(gotOther) != 1 || gotOther[0].Content != "Other session" {
		t.Errorf("History(chat-2) = %+v; want 1 isolated message", gotOther)
	}
}

func TestMemoryStore_AppendEmptySessionID(t *testing.T) {
	store := NewMemoryStore()

	tests := []struct {
		name      string
		sessionID string
	}{
		{name: "empty string", sessionID: ""},
		{name: "whitespace only", sessionID: "   \t\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := store.Append(tc.sessionID, Message{Role: RoleUser, Content: "hi"})
			if !errors.Is(err, ErrEmptySessionID) {
				t.Errorf("Append(%q) error = %v; want %v", tc.sessionID, err, ErrEmptySessionID)
			}
		})
	}
}

func TestMemoryStore_HistoryReturnsDetachedCopy(t *testing.T) {
	store := NewMemoryStore()
	if err := store.Append("chat-1", Message{Role: RoleUser, Content: "original"}); err != nil {
		t.Fatalf("Append() unexpected error: %v", err)
	}

	hist := store.History("chat-1")
	hist[0].Content = "mutated"
	_ = append(hist, Message{Role: RoleAssistant, Content: "extra"})

	got := store.History("chat-1")
	if len(got) != 1 || got[0].Content != "original" {
		t.Errorf("MemoryStore was mutated externally: got %+v; want [{Role:user Content:original}]", got)
	}
}

func TestMemoryStore_ConcurrentAccess(t *testing.T) {
	store := NewMemoryStore()
	const workers = 20
	const turnsPerWorker = 10

	var wg sync.WaitGroup
	wg.Add(workers * 2)

	for i := range workers {
		sessionID := fmt.Sprintf("sess-%d", i%3)

		go func() {
			defer wg.Done()
			for j := range turnsPerWorker {
				msg := Message{Role: RoleUser, Content: fmt.Sprintf("msg-%d", j)}
				if err := store.Append(sessionID, msg); err != nil {
					t.Errorf("Append(%q) unexpected error: %v", sessionID, err)
				}
			}
		}()

		go func() {
			defer wg.Done()
			for range turnsPerWorker {
				_ = store.History(sessionID)
			}
		}()
	}

	wg.Wait()
}
