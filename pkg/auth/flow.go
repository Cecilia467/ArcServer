package auth

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// MaxLoginAttempts is the number of wrong passwords allowed before the
// session is locked out.
const MaxLoginAttempts = 5

// Sink receives chat messages from the authentication flow.
type Sink interface {
	SendMessage(message string)
}

// State is the current step of a login session.
type State int

const (
	StateNew State = iota
	StateConfirm
	StateLogin
	StateAuthed
)

// Session is the per-connection login state machine.
type Session struct {
	username string
	store    *Store
	sink     Sink

	state         State
	firstPassword string
	attempts      int

	started  time.Time
	lastHint time.Time
}

func NewSession(username string, store *Store, sink Sink) *Session {
	session := &Session{
		username: username,
		store:    store,
		sink:     sink,
		started:  time.Now(),
	}
	if store.Has(username) {
		session.state = StateLogin
	} else {
		session.state = StateNew
	}
	return session
}

func (s *Session) Username() string     { return s.username }
func (s *Session) Authenticated() bool  { return s.state == StateAuthed }
func (s *Session) Attempts() int        { return s.attempts }
func (s *Session) StartedAt() time.Time { return s.started }
func (s *Session) HasAccount() bool     { return s.store.Has(s.username) }
func (s *Session) LockedOut() bool      { return s.attempts >= MaxLoginAttempts }

// Prompt sends the message for the current state.
func (s *Session) Prompt() {
	switch s.state {
	case StateNew:
		s.sink.SendMessage("§e[登录] §f检测到这是该 ID 首次进入。请设置密码（6-32 位），直接在聊天栏输入，不要加 /：")
	case StateConfirm:
		s.sink.SendMessage("§e[登录] §f请再次输入相同的密码以确认：")
	case StateLogin:
		s.sink.SendMessage("§e[登录] §f该 ID 已注册，请输入密码：")
	}
}

// HandleInput consumes one line of chat input. It returns true once the
// player is authenticated.
func (s *Session) HandleInput(text string) bool {
	if s.state == StateAuthed {
		return true
	}

	input := strings.TrimSpace(text)
	if input == "" {
		s.Prompt()
		return false
	}

	switch s.state {
	case StateNew:
		if n := utf8.RuneCountInString(input); n < MinPasswordLength || n > MaxPasswordLength {
			s.sink.SendMessage(fmt.Sprintf("§c[登录] 密码长度需为 %d-%d 位，请重新输入：", MinPasswordLength, MaxPasswordLength))
			return false
		}
		s.firstPassword = input
		s.state = StateConfirm
		s.Prompt()

	case StateConfirm:
		if input != s.firstPassword {
			s.firstPassword = ""
			s.state = StateNew
			s.sink.SendMessage("§c[登录] 两次输入不一致，请重新设置密码：")
			s.Prompt()
			return false
		}
		if err := s.store.Register(s.username, input); err != nil {
			s.firstPassword = ""
			s.state = StateNew
			s.sink.SendMessage("§c[登录] 保存密码失败：" + err.Error())
			s.Prompt()
			return false
		}
		s.firstPassword = ""
		s.state = StateAuthed
		s.sink.SendMessage("§a[登录] 密码设置成功，欢迎来到服务器！")

	case StateLogin:
		exists, ok := s.store.Verify(s.username, input)
		if !exists {
			// Account was removed while the player was logging in.
			s.state = StateNew
			s.sink.SendMessage("§e[登录] 该 ID 的密码已被管理员重置，请重新设置密码：")
			s.Prompt()
			return false
		}
		if ok {
			s.state = StateAuthed
			s.sink.SendMessage("§a[登录] 验证成功，欢迎回来！")
			return true
		}

		s.attempts++
		if s.LockedOut() {
			s.sink.SendMessage("§c[登录] 密码错误次数过多，连接将被断开。")
			return false
		}
		s.sink.SendMessage(fmt.Sprintf("§c[登录] 密码错误，请重试（剩余 %d 次）：", MaxLoginAttempts-s.attempts))
	}

	return s.state == StateAuthed
}

// ShouldHint reports whether a "please log in first" hint may be sent now.
// It rate-limits the hint to at most one every three seconds.
func (s *Session) ShouldHint() bool {
	now := time.Now()
	if now.Sub(s.lastHint) < 3*time.Second {
		return false
	}
	s.lastHint = now
	return true
}
