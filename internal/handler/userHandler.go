package handler

import (
	"WarehouseControl/internal/handler/dto"
	"WarehouseControl/internal/storage/entity"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/wb-go/wbf/zlog"
)

func (h *Handler) CreateUser(c *gin.Context) {
	var req dto.CreateUserRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		dto.BadRequest(c, err)
		return
	}

	user := entity.User{
		Username:     req.UserName,
		Role:         req.Role,
		PasswordHash: req.Password,
	}

	created, err := h.User.CreateUser(c.Request.Context(), user)
	if err != nil {
		dto.BadRequest(c, err)
		return
	}

	zlog.Logger.Info().Msgf("Created user: %v", created)
	dto.Created(c, created)
}

func (h *Handler) GetUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		dto.BadRequest(c, err)
		return
	}

	user, err := h.User.GetUserByID(c.Request.Context(), id)
	if err != nil {
		dto.BadRequest(c, err)
		return
	}

	zlog.Logger.Info().Msgf("GetUser: %v", user)
	dto.OK(c, user)
}
