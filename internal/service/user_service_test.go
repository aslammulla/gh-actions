package service

import (
	"errors"
	"testing"

	"github.com/aslammulla/gh-actions/internal/model"
	"github.com/aslammulla/gh-actions/internal/repository"
)

type mockUserRepository struct {
	users map[int]model.User
}

func (m *mockUserRepository) Create(user model.User) (model.User, error) {
	user.ID = len(m.users) + 1
	m.users[user.ID] = user
	return user, nil
}

func (m *mockUserRepository) GetByID(id int) (model.User, error) {
	user, ok := m.users[id]
	if !ok {
		return model.User{}, repository.ErrUserNotFound
	}
	return user, nil
}

func (m *mockUserRepository) GetAll() []model.User {
	users := make([]model.User, 0, len(m.users))
	for _, user := range m.users {
		users = append(users, user)
	}
	return users
}

func TestCreateUser(t *testing.T) {
	repo := &mockUserRepository{users: make(map[int]model.User)}
	svc := NewUserService(repo)

	got, err := svc.CreateUser(model.User{Name: " Aslam ", Email: " aslam@example.com "})
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}
	if got.ID != 1 || got.Name != "Aslam" || got.Email != "aslam@example.com" {
		t.Fatalf("unexpected user: %+v", got)
	}
}

func TestCreateUserRejectsMissingFields(t *testing.T) {
	svc := NewUserService(&mockUserRepository{users: make(map[int]model.User)})
	_, err := svc.CreateUser(model.User{Name: "Aslam"})
	if !errors.Is(err, ErrInvalidUser) {
		t.Fatalf("expected ErrInvalidUser, got %v", err)
	}
}

func TestGetUserRejectsInvalidID(t *testing.T) {
	svc := NewUserService(&mockUserRepository{users: make(map[int]model.User)})
	_, err := svc.GetUser(0)
	if !errors.Is(err, ErrInvalidUser) {
		t.Fatalf("expected ErrInvalidUser, got %v", err)
	}
}
