package service

import (
	"context"
	"errors"
	"log"

	accountsModel "github.com/biswasakashdev/foodcloud/internal/domain/model"
	repos "github.com/biswasakashdev/foodcloud/internal/domain/repository"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	userRepo repos.UserRepository
}

func NewUserService(userRepo repos.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

var (
	ErrInvalidCredentials       = errors.New("invalid credentials")
	ErrUserNotFound             = errors.New("user not found")
	ErrEmailExists              = errors.New("email already exists")
	ErrEmailAndPasswordRequired = errors.New("email and password are required")
	ErrSomethingWentWrong       = errors.New("something went wrong")
	ErrInvalidUserID            = errors.New("invalid user ID")
)

func (s *UserService) ValidateUser(ctx context.Context, email, password string) (*accountsModel.User, error) {

	if email == "" || password == "" {
		return nil, ErrEmailAndPasswordRequired
	}

	user, err := s.userRepo.FindUserByEmail(ctx, email)

	if err != nil {
		return nil, err
	}

	match := bcrypt.CompareHashAndPassword([]byte(user.HashedPassword), []byte(password))

	if match != nil {
		return nil, ErrInvalidCredentials
	}

	return user, nil
}

func (s *UserService) CreateUser(ctx context.Context, firstName, lastName, email, password, avatar string) (*accountsModel.User, error) {

	if email == "" || password == "" {
		return nil, ErrEmailAndPasswordRequired
	}

	userExists, err := s.userRepo.IsEmailExist(ctx, email)
	if err != nil {
		return nil, err
	}
	if userExists {
		return nil, ErrEmailExists
	}

	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user := &accountsModel.User{
		FirstName:      firstName,
		LastName:       lastName,
		Email:          email,
		HashedPassword: string(hashedBytes),
		AccountLocked:  true,
		Avatar:         avatar,
	}
	log.Printf("Saving user with email : %s", user.Email)
	savedUser, err := s.userRepo.CreateUser(ctx, user)

	if err != nil {
		log.Printf("Failed to save user with email : %s error: %v", user.Email, err)
		return nil, err
	}

	log.Printf("Successfully saved user with email : %s", savedUser.Email)
	return savedUser, nil
}

func (s *UserService) GetUserByEmail(ctx context.Context, email string) (*accountsModel.User, error) {
	return s.userRepo.FindUserByEmail(ctx, email)
}

func (s *UserService) GetUserByID(ctx context.Context, id string) (*accountsModel.User, error) {
	return s.userRepo.FindUserByID(ctx, accountsModel.UserID(id))
}
