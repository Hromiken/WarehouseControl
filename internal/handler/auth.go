package handler

import (
	dto "WarehouseControl/internal/handler/dto"

	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
)

// Login - POST /auth/login
func (h *Handler) Login(c *ginext.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.BadRequest(c, err)
		return
	}

	token, err := h.Auth.Login(
		c.Request.Context(),
		req.Username,
		req.Password,
	)
	if err != nil {
		zlog.Logger.Warn().Err(err).Msg("login failed")
		dto.Unauthorized(c, err)
		return
	}

	dto.OK(c, dto.LoginResponse{
		Token: token,
	})
}
