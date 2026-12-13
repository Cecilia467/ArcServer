package auth

import (
	"encoding/hex"
	"path/filepath"
	"testing"
)

func TestPBKDF2SHA256KnownVector(t *testing.T) {
	got := hex.EncodeToString(pbkdf2SHA256([]byte("password"), []byte("salt"), 1, 32))
	want := "120fb6cffcf8b32c43e7225256c4f837a86548c92ccc35480805987cb70be17b"
	if got != want {
		t.Fatalf("pbkdf2 mismatch: got %s want %s", got, want)
	}
}

func TestStoreRegisterVerifyAndReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "accounts.json")

	store := NewStore(path)
	if err := store.Load(); err != nil {
		t.Fatalf("load: %v", err)
	}
	if store.Has("Steve") {
		t.Fatal("unexpected existing account")
	}
	if err := store.Register("Steve", "hunter22"); err != nil {
		t.Fatalf("register: %v", err)
	}
	if !store.Has("steve") {
		t.Fatal("account lookup should be case-insensitive")
	}

	if exists, ok := store.Verify("STEVE", "hunter22"); !exists || !ok {
		t.Fatalf("verify correct password: exists=%v ok=%v", exists, ok)
	}
	if exists, ok := store.Verify("steve", "wrong-password"); !exists || ok {
		t.Fatalf("verify wrong password: exists=%v ok=%v", exists, ok)
	}
	if exists, ok := store.Verify("alex", "hunter22"); exists || ok {
		t.Fatalf("verify unknown account: exists=%v ok=%v", exists, ok)
	}

	reloaded := NewStore(path)
	if err := reloaded.Load(); err != nil {
		t.Fatalf("reload: %v", err)
	}
	if exists, ok := reloaded.Verify("Steve", "hunter22"); !exists || !ok {
		t.Fatal("persisted account should still verify after reload")
	}
	if !reloaded.Remove("steve") {
		t.Fatal("remove should report existing account")
	}
	if reloaded.Remove("steve") {
		t.Fatal("second remove should report missing account")
	}
}

func TestRegisterPasswordPolicy(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "accounts.json"))
	if err := store.Load(); err != nil {
		t.Fatalf("load: %v", err)
	}
	if err := store.Register("Alex", "123"); err == nil {
		t.Fatal("short password should be rejected")
	}
	long := ""
	for i := 0; i < 33; i++ {
		long += "a"
	}
	if err := store.Register("Alex", long); err == nil {
		t.Fatal("too long password should be rejected")
	}
}
