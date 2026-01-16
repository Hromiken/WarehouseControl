package validation

import (
	"WarehouseControl/internal/storage/entity"
	"errors"
	"strings"

	"github.com/google/uuid"
)

var (
	ErrInvalidItemID   = errors.New("invalid item id")
	ErrInvalidItemName = errors.New("invalid item name")
	ErrInvalidQuantity = errors.New("invalid quantity")
)

const (
	maxItemNameLen = 255
	maxQuantity    = 1_000_000
)

func ValidateID(id uuid.UUID) error {
	if id == uuid.Nil {
		return ErrInvalidItemID
	}
	return nil
}

func ValidateCreateItem(item entity.Item) error {
	name := strings.TrimSpace(item.Name)
	if name == "" {
		return ErrInvalidItemName
	}
	if len(name) > maxItemNameLen {
		return ErrInvalidItemName
	}
	if item.Quantity < 0 || item.Quantity > maxQuantity {
		return ErrInvalidQuantity
	}
	return nil
}

func ValidateUpdateItem(item entity.Item) error {
	err := ValidateID(item.ID)
	if err != nil {
		return err
	}
	return ValidateCreateItem(item)
}
