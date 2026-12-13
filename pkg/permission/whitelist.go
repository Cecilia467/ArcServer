package permission

import (
	"encoding/json"
	"os"
	"sort"
	"strings"
	"sync"

	"github.com/scaxe/scaxe-go/pkg/logger"
)

// WhitelistEntry is one entry of whitelist.json.
type WhitelistEntry struct {
	Name     string `json:"name"`
	ClientID int64  `json:"cid,omitempty"`
}

// WhitelistManager stores the server whitelist in whitelist.json.
type WhitelistManager struct {
	mu       sync.RWMutex
	entries  map[string]int64
	filePath string
}

func NewWhitelistManager(path string) *WhitelistManager {
	return &WhitelistManager{
		entries:  make(map[string]int64),
		filePath: path,
	}
}

func (m *WhitelistManager) Load() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	data, err := os.ReadFile(m.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			m.entries = make(map[string]int64)
			return m.saveInternal()
		}
		return err
	}

	var entries []WhitelistEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		logger.Error("Failed to parse whitelist.json", "error", err)
		return err
	}

	m.entries = make(map[string]int64)
	for _, entry := range entries {
		name := strings.TrimSpace(entry.Name)
		if name == "" {
			continue
		}
		m.entries[strings.ToLower(name)] = entry.ClientID
	}

	logger.Info("Loaded whitelist", "count", len(m.entries))
	return nil
}

func (m *WhitelistManager) saveInternal() error {
	names := make([]string, 0, len(m.entries))
	for name := range m.entries {
		names = append(names, name)
	}
	sort.Strings(names)

	entries := make([]WhitelistEntry, 0, len(names))
	for _, name := range names {
		entries = append(entries, WhitelistEntry{Name: name, ClientID: m.entries[name]})
	}

	data, err := json.MarshalIndent(entries, "", "\t")
	if err != nil {
		return err
	}
	return os.WriteFile(m.filePath, data, 0644)
}

func (m *WhitelistManager) IsWhitelisted(name string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	_, ok := m.entries[strings.ToLower(strings.TrimSpace(name))]
	return ok
}

// Add adds a player to the whitelist and persists it. It reports whether the
// entry was newly added.
func (m *WhitelistManager) Add(name string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		return false
	}
	if _, ok := m.entries[key]; ok {
		return false
	}
	m.entries[key] = 0
	if err := m.saveInternal(); err != nil {
		logger.Error("Failed to save whitelist.json", "error", err)
	}
	return true
}

func (m *WhitelistManager) Remove(name string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := strings.ToLower(strings.TrimSpace(name))
	if _, ok := m.entries[key]; !ok {
		return false
	}
	delete(m.entries, key)
	if err := m.saveInternal(); err != nil {
		logger.Error("Failed to save whitelist.json", "error", err)
	}
	return true
}

func (m *WhitelistManager) Names() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	names := make([]string, 0, len(m.entries))
	for name := range m.entries {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
