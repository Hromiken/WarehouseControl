package service

import (
	"WarehouseControl/internal/auth"
	"WarehouseControl/internal/service/interfaces"
	"context"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type AuthService struct {
	users     interfaces.UserStorage
	jwtSecret string
	jwtTTL    time.Duration
}

func NewAuthService(users interfaces.UserStorage, secret string, ttl time.Duration) *AuthService {
	return &AuthService{
		users:     users,
		jwtSecret: secret,
		jwtTTL:    ttl,
	}
}

func (s *AuthService) Login(ctx context.Context, username string, password string) (string, error) {
	user, err := s.users.GetByUsername(ctx, username)
	if err != nil {
		return "", ErrInvalidCredentials
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	)
	if err != nil {
		return "", ErrInvalidCredentials
	}

	token, err := auth.GenerateJWT(
		user.ID,
		user.Role,
		s.jwtSecret,
		s.jwtTTL,
	)
	if err != nil {
		return "", err
	}

	return token, nil
}
