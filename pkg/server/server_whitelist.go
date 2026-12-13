package server

import (
	"github.com/scaxe/scaxe-go/pkg/logger"
	"github.com/scaxe/scaxe-go/pkg/player"
)

const whitelistFile = "whitelist.json"

// SetWhitelistEnabled turns whitelist enforcement on/off and persists it to
// server.properties. When enabling, online players that are not whitelisted
// are kicked.
func (s *Server) SetWhitelistEnabled(enabled bool) {
	s.Config.WhiteList = enabled
	s.SaveConfig()

	if enabled {
		s.kickUnwhitelistedPlayers()
	}
}

func (s *Server) IsWhitelistEnabled() bool {
	return s.Config.WhiteList
}

func (s *Server) AddToWhitelist(name string) bool {
	return s.WhitelistManager.Add(name)
}

func (s *Server) RemoveFromWhitelist(name string) bool {
	return s.WhitelistManager.Remove(name)
}

func (s *Server) ListWhitelist() []string {
	return s.WhitelistManager.Names()
}

func (s *Server) ReloadWhitelist() error {
	return s.WhitelistManager.Load()
}

func (s *Server) kickUnwhitelistedPlayers() {
	s.mu.RLock()
	targets := make([]*player.Player, 0)
	for _, p := range s.PlayersByName {
		if p.LoggedIn && !s.WhitelistManager.IsWhitelisted(p.Username) {
			targets = append(targets, p)
		}
	}
	s.mu.RUnlock()

	for _, p := range targets {
		logger.Warn("Kicking non-whitelisted player", "player", p.Username)
		p.Kick("disconnectionScreen.notAllowed", false)
	}
}
