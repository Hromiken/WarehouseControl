package dto

import "github.com/google/uuid"

type CreateItemRequest struct {
	Name        string `json:"name" binding:"required"`
	Quantity    int64  `json:"quantity" binding:"required,min=0"`
	Description string `json:"description" binding:"omitempty"`
}

type UpdateItemRequest struct {
	ID          uuid.UUID `json:"-"`
	Name        string    `json:"name" binding:"required"`
	Quantity    int64     `json:"quantity" binding:"required,min=0"`
	Description string    `json:"description" binding:"omitempty"`
}
