package interfaces

import (
	"WarehouseControl/internal/storage/entity"
	"context"

	"github.com/google/uuid"
)

type ItemService interface {
	CreateItem(ctx context.Context, item entity.Item, userID uuid.UUID) (*entity.Item, error)
	UpdateItem(ctx context.Context, item entity.Item, userID uuid.UUID) (*entity.Item, error)
	DeleteItem(ctx context.Context, itemID uuid.UUID, userID uuid.UUID) error
	GetItem(ctx context.Context, id uuid.UUID) (*entity.Item, error)
	GetAllItems(ctx context.Context) ([]entity.Item, error)
}

type HistoryService interface {
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]entity.ItemHistory, error)
	GetByItemID(ctx context.Context, itemID uuid.UUID) ([]entity.ItemHistory, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entity.ItemHistory, error)
	GetItemHistoryPaged(
		ctx context.Context,
		itemID uuid.UUID,
		limit int,
		offset int,
	) ([]entity.ItemHistory, error)
}

type AuthService interface {
	Login(ctx context.Context, username, password string) (string, error)
}

type UserService interface {
	CreateUser(ctx context.Context, user entity.User) (*entity.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
}
