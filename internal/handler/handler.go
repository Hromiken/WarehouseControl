package handler

import "WarehouseControl/internal/handler/interfaces"

type Handler struct {
	Item    interfaces.ItemService
	History interfaces.HistoryService
	Auth    interfaces.AuthService
	User    interfaces.UserService
}

func NewHandler(
	item interfaces.ItemService,
	history interfaces.HistoryService,
	auth interfaces.AuthService,
	user interfaces.UserService,
) *Handler {
	return &Handler{
		Item:    item,
		History: history,
		Auth:    auth,
		User:    user,
	}
}
