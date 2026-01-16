package handler

import (
	"WarehouseControl/internal/auth"
	dto "WarehouseControl/internal/handler/dto"
	"WarehouseControl/internal/storage/entity"
	"errors"

	"github.com/google/uuid"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
)

func (h *Handler) CreateItem(c *ginext.Context) {
	var req dto.CreateItemRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		dto.BadRequest(c, err)
		return
	}

	item := entity.Item{
		Name:        req.Name,
		Quantity:    req.Quantity,
		Description: req.Description,
	}

	userID := auth.UserIDFromContext(c.Request.Context())
	if userID == uuid.Nil {
		dto.Unauthorized(c, errors.New("user not authenticated"))
		return
	}

	created, err := h.Item.CreateItem(c.Request.Context(), item, userID)
	if err != nil {
		handleItemError(c, err)
		return
	}

	zlog.Logger.Info().Str("item_id", created.ID.String()).Msg("item created")
	dto.Created(c, created)
}

func (h *Handler) GetAllItems(c *ginext.Context) {
	items, err := h.Item.GetAllItems(c.Request.Context())
	if err != nil {
		handleItemError(c, err)
		return
	}

	dto.OK(c, items)
}

func (h *Handler) GetItem(c *ginext.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		dto.BadRequest(c, err)
		return
	}

	item, err := h.Item.GetItem(c.Request.Context(), id)
	if err != nil {
		handleItemError(c, err)
		return
	}

	dto.OK(c, item)
}

func (h *Handler) UpdateItem(c *ginext.Context) {
	var req dto.UpdateItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.BadRequest(c, err)
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		dto.BadRequest(c, err)
		return
	}

	item := entity.Item{
		ID:          id,
		Name:        req.Name,
		Quantity:    req.Quantity,
		Description: req.Description,
	}

	userID := auth.UserIDFromContext(c.Request.Context())
	if userID == uuid.Nil {
		dto.Unauthorized(c, errors.New("user not authenticated"))
		return
	}

	updated, err := h.Item.UpdateItem(c.Request.Context(), item, userID)
	if err != nil {
		handleItemError(c, err)
		return
	}

	dto.OK(c, updated)
}

func (h *Handler) DeleteItem(c *ginext.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		dto.BadRequest(c, err)
		return
	}

	userID := auth.UserIDFromContext(c.Request.Context())
	if userID == uuid.Nil {
		dto.Unauthorized(c, errors.New("user not authenticated"))
		return
	}

	err = h.Item.DeleteItem(c.Request.Context(), id, userID)
	if err != nil {
		handleItemError(c, err)
		return
	}

	dto.OK(c, ginext.H{"status": "deleted"})
}

func handleItemError(c *ginext.Context, err error) {
	switch {
	case errors.Is(err, entity.ErrItemNotFound):
		dto.NotFound(c, err)
	default:
		dto.Internal(c, err)
	}
}
