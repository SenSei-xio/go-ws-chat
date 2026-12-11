package repository

import (
	"errors"
	"sync"

	"github.com/SenSei-xio/go-ws-chat/model"
)

var (
	ErrUserExists   = errors.New("用户名已存在")
	ErrUserNotFound = errors.New("用户不存在")
)

// UserStore 是内存用户表。
// 为什么加锁：HTTP 请求是并发进来的，map 本身不支持并发写（会 fatal error:
// concurrent map writes，而且这个错误 recovery 抓不住，直接打死进程）。
type UserStore struct {
	mu     sync.RWMutex
	byID   map[int64]*model.User
	byName map[string]*model.User
	nextID int64
}

func NewUserStore() *UserStore {
	return &UserStore{
		byID:   make(map[int64]*model.User),
		byName: make(map[string]*model.User),
		nextID: 1,
	}
}

func (s *UserStore) Create(username, passwordHash string) (*model.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.byName[username]; ok {
		return nil, ErrUserExists
	}
	u := &model.User{
		ID:       s.nextID,
		Username: username,
		Password: passwordHash,
	}
	s.nextID++
	s.byID[u.ID] = u
	s.byName[u.Username] = u
	return u, nil
}

func (s *UserStore) FindByName(username string) (*model.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	u, ok := s.byName[username]
	if !ok {
		return nil, ErrUserNotFound
	}
	return u, nil
}

func (s *UserStore) FindByID(id int64) (*model.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	u, ok := s.byID[id]
	if !ok {
		return nil, ErrUserNotFound
	}
	return u, nil
}
