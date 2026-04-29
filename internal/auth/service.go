package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/logx"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/model"
	"github.com/qasimrazamalik-coder/airplane-ticketing-system-go/internal/store"
)

var (
	ErrDuplicateUser = errors.New("username already exists")
	ErrInvalidLogin  = errors.New("invalid username or password")
	ErrWeakInput     = errors.New("username must be 3+ characters and password 6+ characters")
)

type Service struct {
	store  *store.Store
	logger *logx.Logger
	loaded bool
	users  []model.User
}

func New(st *store.Store, logger *logx.Logger) *Service {
	return &Service{store: st, logger: logger}
}

func (s *Service) Register(username, password string, role model.Role) (model.User, error) {
	if err := s.ensureLoaded(); err != nil {
		return model.User{}, err
	}
	username = strings.TrimSpace(username)
	if len(username) < 3 || len(password) < 6 {
		return model.User{}, ErrWeakInput
	}
	for _, user := range s.users {
		if user.Username == username {
			return model.User{}, ErrDuplicateUser
		}
	}
	salt, err := randomHex(16)
	if err != nil {
		return model.User{}, err
	}
	user := model.User{
		ID:           fmt.Sprintf("USR-%d", time.Now().UnixNano()),
		Username:     username,
		PasswordSalt: salt,
		PasswordHash: hash(password, salt),
		Role:         role,
	}
	s.users = append(s.users, user)
	if err := s.store.SaveUsers(s.users); err != nil {
		return model.User{}, err
	}
	s.logger.Info("registered user " + username)
	return user, nil
}

func (s *Service) Login(username, password string) (model.User, error) {
	if err := s.ensureLoaded(); err != nil {
		return model.User{}, err
	}
	for _, user := range s.users {
		if user.Username == username && user.PasswordHash == hash(password, user.PasswordSalt) {
			s.logger.Info("login success " + username)
			return user, nil
		}
	}
	s.logger.Error("login failed " + username)
	return model.User{}, ErrInvalidLogin
}

func (s *Service) ensureLoaded() error {
	if s.loaded {
		return nil
	}
	users, err := s.store.LoadUsers()
	if err != nil {
		return err
	}
	s.users = users
	s.loaded = true
	return nil
}

func hash(password, salt string) string {
	sum := sha256.Sum256([]byte(salt + ":" + password))
	return hex.EncodeToString(sum[:])
}

func randomHex(n int) (string, error) {
	bytes := make([]byte, n)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
