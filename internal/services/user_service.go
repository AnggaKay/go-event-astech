package services

import (
	"github.com/AnggaKay/go-event/internal/models"
	"github.com/AnggaKay/go-event/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type userService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *userService {
	return &userService{repo: repo}
}

func (s *userService) RegisterUser(user *model.User) error {
	bytes, err := bcrypt.GenerateFromPassword([]byte(user.PasswordHash), 14)
	if err != nil {
		return err
	}

	user.PasswordHash = string(bytes)
	return s.repo.CreateUser(user)
}