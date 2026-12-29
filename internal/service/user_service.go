package service

import (
	"errors"
	"strings"

	"github.com/aslammulla/gh-actions/internal/model"
	"github.com/aslammulla/gh-actions/internal/repository"
)

var ErrInvalidUser = errors.New("invalid user details")

type UserService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateUser(user model.User) (model.User, error) {
	if strings.TrimSpace(user.Name) == "" || strings.TrimSpace(user.Email) == "" {
		return model.User{}, ErrInvalidUser
	}
	user.Name = strings.TrimSpace(user.Name)
	user.Email = strings.TrimSpace(user.Email)
	return s.repo.Create(user)
}

func (s *UserService) GetUser(id int) (model.User, error) {
	if id <= 0 {
		return model.User{}, ErrInvalidUser
	}
	return s.repo.GetByID(id)
}

func (s *UserService) GetUsers() []model.User {
	return s.repo.GetAll()
}
