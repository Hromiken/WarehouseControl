package interfaces

import (
	"context"

	"WarehouseControl/internal/storage/entity"

	"github.com/google/uuid"
)

type ItemStorage interface {
	CreateItem(ctx context.Context, item entity.Item, userID uuid.UUID) (*entity.Item, error)
	GetItem(ctx context.Context, id uuid.UUID) (*entity.Item, error)
	GetAllItems(ctx context.Context) ([]entity.Item, error)
	UpdateItem(ctx context.Context, item *entity.Item, userID uuid.UUID) (*entity.Item, error)
	DeleteItem(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
}

type HistoryStorage interface {
	GetByID(ctx context.Context, id uuid.UUID) (*entity.ItemHistory, error)
	GetByItemID(ctx context.Context, itemID uuid.UUID) ([]entity.ItemHistory, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]entity.ItemHistory, error)
	GetByItemIDWithPagination(
		ctx context.Context,
		itemID uuid.UUID,
		limit int,
		offset int,
	) ([]entity.ItemHistory, error)
}

type UserStorage interface {
	Create(ctx context.Context, user entity.User) (*entity.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
	GetByUsername(ctx context.Context, username string) (*entity.User, error)
	List(ctx context.Context) ([]entity.User, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
