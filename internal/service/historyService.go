package service

import (
	"WarehouseControl/internal/service/interfaces"
	"WarehouseControl/internal/service/validation"
	"WarehouseControl/internal/storage/entity"
	"context"

	"github.com/google/uuid"
	"github.com/wb-go/wbf/zlog"
)

type HistoryService struct {
	history interfaces.HistoryStorage
}

func NewHistoryService(history interfaces.HistoryStorage) *HistoryService {
	return &HistoryService{
		history: history,
	}
}

func (h *HistoryService) GetByUserID(ctx context.Context, userID uuid.UUID) ([]entity.ItemHistory, error) {
	log := zlog.Logger

	result, err := h.history.GetByUserID(ctx, userID)
	if err != nil {
		log.Error().Err(err).Msg("get history by user failed")
		return nil, err
	}

	return result, nil
}

func (h *HistoryService) GetByItemID(ctx context.Context, itemID uuid.UUID) ([]entity.ItemHistory, error) {
	log := zlog.Logger

	result, err := h.history.GetByItemID(ctx, itemID)
	if err != nil {
		log.Error().Err(err).Msg("get history by item failed")
		return nil, err
	}

	return result, nil
}

func (h *HistoryService) GetByID(ctx context.Context, id uuid.UUID) (*entity.ItemHistory, error) {
	log := zlog.Logger

	err := validation.ValidateID(id)
	if err != nil {
		log.Error().Err(err).Msg("validate item failed")
		return nil, err
	}

	result, err := h.history.GetByID(ctx, id)
	if err != nil {
		log.Error().Err(err).Msg("get history by id failed")
		return nil, err
	}

	return result, nil
}

func (h *HistoryService) GetItemHistoryPaged(
	ctx context.Context,
	itemID uuid.UUID,
	limit int,
	offset int,
) ([]entity.ItemHistory, error) {

	log := zlog.Logger

	err := validation.ValidateID(itemID)
	if err != nil {
		log.Error().Err(err).Msg("validate item failed")
		return nil, err
	}

	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	history, err := h.history.GetByItemIDWithPagination(ctx, itemID, limit, offset)
	if err != nil {
		log.Error().Err(err).Msg("get history paged failed")
		return nil, err
	}

	return history, nil
}
