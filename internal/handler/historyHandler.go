package handler

import (
	dto "WarehouseControl/internal/handler/dto"
	"encoding/csv"
	"time"

	"github.com/google/uuid"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
)

func (h *Handler) GetHistoryByID(c *ginext.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		dto.BadRequest(c, err)
		return
	}

	history, err := h.History.GetByID(c.Request.Context(), id)
	if err != nil {
		handleHistoryError(c, err)
		return
	}

	dto.OK(c, history)
}

func (h *Handler) GetHistoryByUser(c *ginext.Context) {
	userID, err := uuid.Parse(c.Param("user_id"))
	if err != nil {
		dto.BadRequest(c, err)
		return
	}

	history, err := h.History.GetByUserID(c.Request.Context(), userID)
	if err != nil {
		handleHistoryError(c, err)
		return
	}

	dto.OK(c, history)
}

// GetHistoryByItem - GET /history/item/:item_id
func (h *Handler) GetHistoryByItem(c *ginext.Context) {
	itemID, err := uuid.Parse(c.Param("item_id"))
	if err != nil {
		dto.BadRequest(c, err)
		return
	}

	result, err := h.History.GetByItemID(c.Request.Context(), itemID)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("get history by item failed")
		handleHistoryError(c, err)
		return
	}

	dto.OK(c, result)
}

func handleHistoryError(c *ginext.Context, err error) {
	switch {
	default:
		dto.Internal(c, err)
	}
}

func (h *Handler) ExportChangesCSV(c *ginext.Context) {
	itemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		dto.BadRequest(c, err)
		return
	}

	result, err := h.History.GetByItemID(c.Request.Context(), itemID)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("get history by item failed")
		handleHistoryError(c, err)
		return
	}

	c.Header("Content-Type", "text/csv")
	c.Header("Content-Disposition", "attachment; filename=\"history.csv\"")

	writer := csv.NewWriter(c.Writer)
	defer writer.Flush()

	_ = writer.Write([]string{
		"ID",
		"ItemID",
		"UserID",
		"CreatedAt",
		"OldValue",
		"NewValue",
	})

	for _, item := range result {
		userID := ""
		if item.UserID != nil {
			userID = item.UserID.String()
		}

		oldVal := ""
		if item.OldValue != nil {
			oldVal = string(*item.OldValue)
		}

		newVal := ""
		if item.NewValue != nil {
			newVal = string(*item.NewValue)
		}

		_ = writer.Write([]string{
			item.ID.String(),
			item.ItemID.String(),
			userID,
			item.CreatedAt.Format(time.RFC3339),
			oldVal,
			newVal,
		})
	}
}
