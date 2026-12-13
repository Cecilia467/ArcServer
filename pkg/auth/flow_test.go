package auth

import (
	"path/filepath"
	"testing"
)

type fakeSink struct {
	messages []string
}

func (f *fakeSink) SendMessage(message string) {
	f.messages = append(f.messages, message)
}

func newTestStore(t *testing.T) *Store {
	t.Helper()
	store := NewStore(filepath.Join(t.TempDir(), "accounts.json"))
	if err := store.Load(); err != nil {
		t.Fatalf("load store: %v", err)
	}
	return store
}

func TestFirstLoginRegisterFlow(t *testing.T) {
	store := newTestStore(t)
	sink := &fakeSink{}

	session := NewSession("Steve", store, sink)
	session.Prompt()
	if session.Authenticated() {
		t.Fatal("new session must not be authenticated")
	}

	if session.HandleInput("abc") {
		t.Fatal("short password must not authenticate")
	}
	if store.Has("steve") {
		t.Fatal("account must not be created before confirmation")
	}

	if session.HandleInput("secret123") {
		t.Fatal("first entry must not authenticate yet")
	}
	if session.HandleInput("secret123") != true {
		t.Fatal("confirmation should authenticate")
	}
	if !session.Authenticated() {
		t.Fatal("session should be authenticated after confirmation")
	}
	if !store.Has("steve") {
		t.Fatal("account should be persisted")
	}
	if exists, ok := store.Verify("Steve", "secret123"); !exists || !ok {
		t.Fatal("stored password should verify")
	}
}

func TestConfirmMismatchRestartsRegistration(t *testing.T) {
	store := newTestStore(t)
	sink := &fakeSink{}
	session := NewSession("Alex", store, sink)

	session.HandleInput("secret123")
	if session.HandleInput("different1") {
		t.Fatal("mismatched confirmation must not authenticate")
	}
	if store.Has("alex") {
		t.Fatal("account must not be created on mismatch")
	}
	if session.state != StateNew {
		t.Fatalf("state should reset to StateNew, got %v", session.state)
	}
}

func TestSecondLoginFlow(t *testing.T) {
	store := newTestStore(t)
	if err := store.Register("Steve", "secret123"); err != nil {
		t.Fatalf("register: %v", err)
	}

	sink := &fakeSink{}
	session := NewSession("Steve", store, sink)
	session.Prompt()

	if session.HandleInput("wrongpass") {
		t.Fatal("wrong password must not authenticate")
	}
	if session.Authenticated() {
		t.Fatal("session must stay locked before correct password")
	}
	if session.HandleInput("secret123") != true {
		t.Fatal("correct password should authenticate")
	}
}

func TestTooManyAttemptsLockOut(t *testing.T) {
	store := newTestStore(t)
	if err := store.Register("Steve", "secret123"); err != nil {
		t.Fatalf("register: %v", err)
	}

	sink := &fakeSink{}
	session := NewSession("Steve", store, sink)

	for i := 0; i < MaxLoginAttempts; i++ {
		session.HandleInput("wrongpass")
	}
	if !session.LockedOut() {
		t.Fatal("session should be locked out after too many attempts")
	}
	if session.Authenticated() {
		t.Fatal("locked out session must not be authenticated")
	}
}
