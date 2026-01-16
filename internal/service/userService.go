package service

import (
	"WarehouseControl/internal/service/interfaces"
	"WarehouseControl/internal/service/validation"
	"WarehouseControl/internal/storage/entity"
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/wb-go/wbf/zlog"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	user interfaces.UserStorage
}

func NewUserService(user interfaces.UserStorage) *UserService {
	return &UserService{user: user}
}

func (u *UserService) GetUserByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	log := zlog.Logger

	user, err := u.user.GetByID(ctx, id)
	if err != nil {
		log.Error().Err(err).Msg("get user by ID failed")
		return nil, err
	}

	return user, nil
}

// CreateUser - создать пользователя.
func (u *UserService) CreateUser(ctx context.Context, user entity.User) (*entity.User, error) {
	log := zlog.Logger

	err := validation.ValidateID(user.ID)
	if err != nil {
		log.Error().Err(err).Msg("Invalid user ID")
	}

	// Хешировать пароль только если он не выглядит как bcrypt хеш
	if !strings.HasPrefix(user.PasswordHash, "$2a$") {
		hash, err := bcrypt.GenerateFromPassword([]byte(user.PasswordHash), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		user.PasswordHash = string(hash)
	}

	created, err := u.user.Create(ctx, user)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create user")
		return nil, err
	}

	return created, nil
}
