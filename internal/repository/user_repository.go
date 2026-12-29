package repository

import (
	"errors"
	"sync"

	"github.com/aslammulla/gh-actions/internal/model"
)

var ErrUserNotFound = errors.New("user not found")

type UserRepository interface {
	Create(user model.User) (model.User, error)
	GetByID(id int) (model.User, error)
	GetAll() []model.User
}

type InMemoryUserRepository struct {
	mu     sync.RWMutex
	users  map[int]model.User
	nextID int
}

func NewUserRepository() *InMemoryUserRepository {
	return &InMemoryUserRepository{
		users:  make(map[int]model.User),
		nextID: 1,
	}
}

func (r *InMemoryUserRepository) Create(user model.User) (model.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	user.ID = r.nextID
	r.nextID++
	r.users[user.ID] = user
	return user, nil
}

func (r *InMemoryUserRepository) GetByID(id int) (model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, ok := r.users[id]
	if !ok {
		return model.User{}, ErrUserNotFound
	}
	return user, nil
}

func (r *InMemoryUserRepository) GetAll() []model.User {
	r.mu.RLock()
	defer r.mu.RUnlock()

	users := make([]model.User, 0, len(r.users))
	for _, user := range r.users {
		users = append(users, user)
	}
	return users
}
