package server

import (
	"github.com/scaxe/scaxe-go/pkg/logger"
	"github.com/scaxe/scaxe-go/pkg/protocol"
)

// SaveConfig persists the current configuration back to server.properties.
func (s *Server) SaveConfig() {
	path := s.ConfigPath
	if path == "" {
		path = "server.properties"
	}
	if err := s.Config.Save(path); err != nil {
		logger.Warn("Failed to save server.properties", "error", err)
	}
}

func (s *Server) BroadcastMessage(message string) {
	textPk := protocol.NewTextPacket()
	textPk.TextType = protocol.TextTypeRaw
	textPk.Message = message
	s.BroadcastPacket(textPk)
}

func (s *Server) GetTime() int {
	if s.Level != nil {
		return int(s.Level.GetTime())
	}
	return 0
}

func (s *Server) SetTime(t int) {
	if s.Level != nil {
		s.Level.SetTime(int64(t))

		timePk := protocol.NewSetTimePacket()
		timePk.Time = int32(t)
		timePk.Started = true
		s.BroadcastPacket(timePk)
	}
}

func (s *Server) GetAverageTPS() float64 {
	return s.GetTPS()
}

func (s *Server) GetDifficulty() int {
	return s.Config.Difficulty
}

func (s *Server) SetDifficulty(difficulty int) {
	if difficulty < 0 {
		difficulty = 0
	}
	if difficulty > 3 {
		difficulty = 3
	}
	s.Config.Difficulty = difficulty

	s.mu.RLock()
	for _, p := range s.PlayersByName {
		p.Difficulty = difficulty
	}
	s.mu.RUnlock()

	diffPk := protocol.NewSetDifficultyPacket()
	diffPk.Difficulty = int32(difficulty)
	s.BroadcastPacket(diffPk)

	s.SaveConfig()
}

func (s *Server) GetSeed() int64 {
	if s.Level != nil {
		return s.Level.GetSeed()
	}
	return 0
}

func (s *Server) GetWeather() int {
	if s.Level != nil {
		return s.Level.GetWeather()
	}
	return 0
}

func (s *Server) SetWeather(w int) {
	if s.Level == nil {
		return
	}
	s.Level.SetWeather(w)
	for _, pk := range s.Level.MakeWeatherPackets() {
		s.BroadcastPacket(pk)
	}
}
