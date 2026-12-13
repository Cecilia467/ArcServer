package server

import (
	"strings"
	"time"

	"github.com/scaxe/scaxe-go/pkg/auth"
	"github.com/scaxe/scaxe-go/pkg/logger"
	"github.com/scaxe/scaxe-go/pkg/player"
	"github.com/scaxe/scaxe-go/pkg/protocol"
)

const (
	authStoreFile = "accounts.json"
	authTimeout   = 120 * time.Second
)

// initAuth loads the account store and enables login verification.
func (s *Server) initAuth() {
	if !s.Config.AuthEnabled {
		logger.Server("Login verification disabled")
		return
	}

	store := auth.NewStore(authStoreFile)
	if err := store.Load(); err != nil {
		logger.Error("Failed to load accounts.json, login verification disabled", "error", err)
		return
	}

	s.authStore = store
	s.authSessions = make(map[string]*auth.Session)
	logger.Server("Login verification enabled", "accounts", store.Count())
}

func (s *Server) authEnabled() bool {
	return s.Config.AuthEnabled && s.authStore != nil && s.authSessions != nil
}

// beginAuth registers a login session for a freshly logged-in player.
func (s *Server) beginAuth(p *player.Player) {
	if !s.authEnabled() {
		return
	}

	session := auth.NewSession(p.Username, s.authStore, p)

	s.authMu.Lock()
	s.authSessions[strings.ToLower(p.Username)] = session
	s.authMu.Unlock()
}

func (s *Server) authSession(name string) *auth.Session {
	if !s.authEnabled() {
		return nil
	}

	s.authMu.Lock()
	defer s.authMu.Unlock()

	return s.authSessions[strings.ToLower(name)]
}

// needsAuth reports whether the player has not completed login verification
// yet (movement and interaction are blocked while this is true).
func (s *Server) needsAuth(p *player.Player) bool {
	if !s.authEnabled() || p == nil || !p.LoggedIn {
		return false
	}

	session := s.authSession(p.Username)
	if session == nil {
		return false
	}
	return !session.Authenticated()
}

// promptAuth sends the initial login/register prompt.
func (s *Server) promptAuth(p *player.Player) {
	session := s.authSession(p.Username)
	if session == nil || session.Authenticated() {
		return
	}
	session.Prompt()
}

// handleAuthInput feeds one chat line into the player's login session.
func (s *Server) handleAuthInput(p *player.Player, text string) {
	session := s.authSession(p.Username)
	if session == nil {
		return
	}

	authenticated := session.HandleInput(text)

	if session.LockedOut() {
		s.removeAuth(p.Username)
		logger.Warn("Login failed: too many attempts", "player", p.Username, "address", p.GetAddress())
		p.Kick("§c密码错误次数过多，连接已断开", false)
		return
	}

	if authenticated {
		logger.Info("Player authenticated", "player", p.Username, "address", p.GetAddress())
	}
}

func (s *Server) removeAuth(name string) {
	if s.authSessions == nil {
		return
	}

	s.authMu.Lock()
	delete(s.authSessions, strings.ToLower(name))
	s.authMu.Unlock()
}

// checkAuthTimeouts kicks players that never completed login verification.
func (s *Server) checkAuthTimeouts() {
	if !s.authEnabled() {
		return
	}

	now := time.Now()
	expired := make([]string, 0)

	s.authMu.Lock()
	for key, session := range s.authSessions {
		if session.Authenticated() {
			continue
		}
		if now.Sub(session.StartedAt()) > authTimeout {
			delete(s.authSessions, key)
			expired = append(expired, session.Username())
		}
	}
	s.authMu.Unlock()

	for _, name := range expired {
		s.mu.RLock()
		p := s.PlayersByName[name]
		s.mu.RUnlock()
		if p == nil {
			continue
		}
		logger.Warn("Login timeout", "player", name)
		p.Kick("§c登录超时，请重新连接", false)
	}
}

// revertPlayerPosition sends a movement correction to the client.
func (s *Server) revertPlayerPosition(p *player.Player) {
	revertPk := protocol.NewMovePlayerPacket()
	revertPk.EntityID = p.GetID()
	revertPk.X = float32(p.Position.X)
	revertPk.Y = float32(p.Position.Y) + 1.62
	revertPk.Z = float32(p.Position.Z)
	revertPk.Yaw = float32(p.Yaw)
	revertPk.Pitch = float32(p.Pitch)
	revertPk.Mode = 1
	s.sendPacket(p, revertPk)
}

// ResetPassword removes a player's password so they can register again on
// their next login. If the player is online, verification is restarted.
func (s *Server) ResetPassword(name string) bool {
	if !s.authEnabled() {
		return false
	}

	existed := s.authStore.Remove(name)

	key := strings.ToLower(strings.TrimSpace(name))
	var target *player.Player
	s.mu.RLock()
	for _, p := range s.PlayersByName {
		if strings.ToLower(p.Username) == key {
			target = p
			break
		}
	}
	s.mu.RUnlock()

	if target != nil && target.LoggedIn {
		session := auth.NewSession(target.Username, s.authStore, target)
		s.authMu.Lock()
		s.authSessions[key] = session
		s.authMu.Unlock()
		session.Prompt()
	}

	return existed
}
