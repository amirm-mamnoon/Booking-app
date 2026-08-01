package services

import (
	"net/mail"

	"github.com/amirm-mamnoon/booking-app/internal/models"
	"github.com/amirm-mamnoon/booking-app/internal/repositories"
)

type CreateUserInput struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type UserService interface {
	CreateUser(input CreateUserInput) (*models.User, error)
	GetUserByID(id uint) (*models.User, error)
	GetUserByEmail(email string) (*models.User, error)
}

type userService struct {
	userRepo repositories.UserRepository
}

func NewUserService(userRepo repositories.UserRepository) UserService {
	return &userService{
		userRepo: userRepo,
	}
}

func (s *userService) CreateUser(input CreateUserInput) (*models.User, error) {
	// 1. Validate Input
	if input.Name == "" || input.Email == "" {
		return nil, ErrInvalidUserInput
	}

	// Validate email format
	if _, err := mail.ParseAddress(input.Email); err != nil {
		return nil, ErrInvalidUserInput
	}

	// 2. Check for duplicates
	existingUser, err := s.userRepo.GetByEmail(input.Email)
	if err != nil && err.Error() != "User not found" {
		// An actual database error occurred
		return nil, err
	}
	if existingUser != nil {
		return nil, ErrEmailAlreadyExists
	}

	// 3. Create the user
	user := &models.User{
		Name:  input.Name,
		Email: input.Email,
	}

	err = s.userRepo.Create(user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *userService) GetUserByID(id uint) (*models.User, error) {
	return s.userRepo.GetByID(id)
}

func (s *userService) GetUserByEmail(email string) (*models.User, error) {
	return s.userRepo.GetByEmail(email)
}
