package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/scaxe/scaxe-go/pkg/logger"
)

const (
	// DefaultIterations is the PBKDF2 iteration count used for new accounts.
	DefaultIterations = 120000
	// SaltLength is the number of random bytes of salt per account.
	SaltLength = 16
	// KeyLength is the derived key length in bytes.
	KeyLength = 32

	MinPasswordLength = 6
	MaxPasswordLength = 32
)

var (
	ErrPasswordLength = errors.New("password must be 6-32 characters long")
	ErrAccountExists  = errors.New("account already exists")
)

// Account is one stored player account.
type Account struct {
	Salt       string `json:"salt"`
	Hash       string `json:"hash"`
	Iterations int    `json:"iterations"`
	Created    string `json:"created"`
	LastLogin  string `json:"last_login,omitempty"`
}

type storeFile struct {
	Version  int                 `json:"version"`
	Accounts map[string]*Account `json:"accounts"`
}

// Store persists password accounts in a JSON file.
type Store struct {
	mu       sync.RWMutex
	path     string
	accounts map[string]*Account
}

func NewStore(path string) *Store {
	return &Store{
		path:     path,
		accounts: make(map[string]*Account),
	}
}

func normalizeName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

func (s *Store) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			s.accounts = make(map[string]*Account)
			return s.saveLocked()
		}
		return err
	}

	var file storeFile
	if err := json.Unmarshal(data, &file); err != nil {
		return err
	}
	if file.Accounts == nil {
		file.Accounts = make(map[string]*Account)
	}
	s.accounts = file.Accounts

	logger.Info("Loaded player accounts", "count", len(s.accounts))
	return nil
}

func (s *Store) saveLocked() error {
	if s.accounts == nil {
		s.accounts = make(map[string]*Account)
	}
	data, err := json.MarshalIndent(storeFile{Version: 1, Accounts: s.accounts}, "", "\t")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0600)
}

func (s *Store) Has(name string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	_, ok := s.accounts[normalizeName(name)]
	return ok
}

func (s *Store) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.accounts)
}

// Verify checks a password. It reports whether the account exists and whether
// the password matched.
func (s *Store) Verify(name, password string) (exists bool, ok bool) {
	key := normalizeName(name)

	s.mu.RLock()
	acc, found := s.accounts[key]
	if !found {
		s.mu.RUnlock()
		return false, false
	}
	salt, errSalt := base64.StdEncoding.DecodeString(acc.Salt)
	stored, errHash := base64.StdEncoding.DecodeString(acc.Hash)
	iterations := acc.Iterations
	s.mu.RUnlock()

	if errSalt != nil || errHash != nil || len(salt) == 0 || iterations <= 0 {
		return true, false
	}

	derived := deriveKey(password, salt, iterations, len(stored))
	if subtle.ConstantTimeCompare(derived, stored) != 1 {
		return true, false
	}

	s.mu.Lock()
	if acc, found := s.accounts[key]; found {
		acc.LastLogin = time.Now().UTC().Format(time.RFC3339)
		if err := s.saveLocked(); err != nil {
			logger.Warn("Failed to save accounts.json", "error", err)
		}
	}
	s.mu.Unlock()

	return true, true
}

// Register creates a new account. The caller must make sure the account does
// not exist beforehand.
func (s *Store) Register(name, password string) error {
	if len([]rune(password)) < MinPasswordLength || len([]rune(password)) > MaxPasswordLength {
		return ErrPasswordLength
	}

	salt := make([]byte, SaltLength)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	derived := deriveKey(password, salt, DefaultIterations, KeyLength)

	account := &Account{
		Salt:       base64.StdEncoding.EncodeToString(salt),
		Hash:       base64.StdEncoding.EncodeToString(derived),
		Iterations: DefaultIterations,
		Created:    time.Now().UTC().Format(time.RFC3339),
	}

	key := normalizeName(name)

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.accounts[key]; exists {
		return ErrAccountExists
	}
	s.accounts[key] = account
	return s.saveLocked()
}

// Remove deletes an account. It reports whether the account existed.
func (s *Store) Remove(name string) bool {
	key := normalizeName(name)

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.accounts[key]; !exists {
		return false
	}
	delete(s.accounts, key)
	if err := s.saveLocked(); err != nil {
		logger.Warn("Failed to save accounts.json", "error", err)
	}
	return true
}

// deriveKey derives a key from password and salt with PBKDF2-HMAC-SHA256.
func deriveKey(password string, salt []byte, iterations, keyLength int) []byte {
	return pbkdf2SHA256([]byte(password), salt, iterations, keyLength)
}

func pbkdf2SHA256(password, salt []byte, iterations, keyLength int) []byte {
	const hashLength = sha256.Size

	if iterations < 1 {
		iterations = 1
	}
	if keyLength <= 0 {
		return nil
	}

	blocks := (keyLength + hashLength - 1) / hashLength
	derived := make([]byte, 0, blocks*hashLength)
	buf := make([]byte, 4)

	for block := 1; block <= blocks; block++ {
		binary.BigEndian.PutUint32(buf, uint32(block))

		mac := hmac.New(sha256.New, password)
		mac.Write(salt)
		mac.Write(buf)
		u := mac.Sum(nil)

		t := make([]byte, len(u))
		copy(t, u)

		for i := 1; i < iterations; i++ {
			mac = hmac.New(sha256.New, password)
			mac.Write(u)
			u = mac.Sum(nil)
			for j := range t {
				t[j] ^= u[j]
			}
		}
		derived = append(derived, t...)
	}

	return derived[:keyLength]
}
