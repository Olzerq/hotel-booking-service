package service

import (
	"context"
	"golang.org/x/crypto/bcrypt"
	"hotelBook/internal/repository"
)

type AuthService struct {
	users *repository.UserRepository
}

func NewAuthService(users *repository.UserRepository) *AuthService {
	return &AuthService{users: users}
}

func (s *AuthService) Register(
	ctx context.Context,
	email string,
	password string,
) error {

	_, err := s.users.GetByEmail(ctx, email)
	if err == nil {
		return ErrUserAlreadyExists
	}

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return err
	}

	_, err = s.users.Create(
		ctx,
		email,
		string(hash),
		"client",
	)

	return err
}

func (s *AuthService) Login(
	ctx context.Context,
	email string,
	password string,
) (int64, string, error) {

	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		return 0, "", ErrInvalidCredentials
	}
	
	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	)
	if err != nil {
		return 0, "", ErrInvalidCredentials
	}

	return user.ID, user.Role, nil
}
