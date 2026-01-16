package service

import (
	"WarehouseControl/internal/service/interfaces"
	"WarehouseControl/internal/service/validation"
	"WarehouseControl/internal/storage/entity"
	"context"

	"github.com/google/uuid"
	"github.com/wb-go/wbf/zlog"
)

type ItemService struct {
	items interfaces.ItemStorage
}

func NewItemService(items interfaces.ItemStorage) *ItemService {
	return &ItemService{items: items}
}

func (s *ItemService) CreateItem(ctx context.Context, item entity.Item, userID uuid.UUID) (*entity.Item, error) {
	log := zlog.Logger

	err := validation.ValidateCreateItem(item)
	if err != nil {
		log.Warn().Err(err).Msg("validation failed")
		return nil, err
	}

	created, err := s.items.CreateItem(ctx, item, userID)
	if err != nil {
		log.Error().Err(err).Msg("create item failed")
		return nil, err
	}

	return created, nil
}

func (s *ItemService) GetItem(ctx context.Context, id uuid.UUID) (*entity.Item, error) {
	log := zlog.Logger

	item, err := s.items.GetItem(ctx, id)
	if err != nil {
		log.Error().Err(err).Msg("get item failed")
		return nil, err
	}

	return item, nil
}

func (s *ItemService) GetAllItems(ctx context.Context) ([]entity.Item, error) {
	log := zlog.Logger

	items, err := s.items.GetAllItems(ctx)
	if err != nil {
		log.Error().Err(err).Msg("get all items failed")
		return nil, err
	}

	return items, nil
}

func (s *ItemService) UpdateItem(ctx context.Context, item entity.Item, userID uuid.UUID) (*entity.Item, error) {
	log := zlog.Logger

	err := validation.ValidateUpdateItem(item)
	if err != nil {
		log.Warn().Err(err).Msg("validation failed")
		return nil, err
	}

	updated, err := s.items.UpdateItem(ctx, &item, userID)
	if err != nil {
		log.Error().Err(err).Msg("update item failed")
		return nil, err
	}

	return updated, nil
}

func (s *ItemService) DeleteItem(ctx context.Context, itemID uuid.UUID, userID uuid.UUID) error {
	log := zlog.Logger

	err := validation.ValidateID(itemID)
	if err != nil {
		log.Warn().Err(err).Msg("validation failed")
		return err
	}

	err = s.items.DeleteItem(ctx, itemID, userID)
	if err != nil {
		log.Error().Err(err).Msg("delete item failed")
		return err
	}

	return nil
}
