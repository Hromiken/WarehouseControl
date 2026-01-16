package entity

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Item struct {
	ID          uuid.UUID `db:"id" json:"id"`
	Name        string    `db:"name" json:"name"`
	Description string    `db:"description" json:"description"`
	Quantity    int64     `db:"quantity" json:"quantity"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
}

type User struct {
	ID           uuid.UUID `db:"id" json:"id"`
	Username     string    `db:"username" json:"username"`
	PasswordHash string    `db:"password_hash_hash" json:"-"`
	Role         string    `db:"role" json:"role"`
}

type ItemHistory struct {
	ID        uuid.UUID        `db:"id" json:"id"`
	ItemID    uuid.UUID        `db:"item_id" json:"item_id"`
	Action    string           `db:"action" json:"action"`
	OldValue  *json.RawMessage `db:"old_value" json:"old_value"`
	NewValue  *json.RawMessage `db:"new_value" json:"new_value"`
	UserID    *uuid.UUID       `db:"user_id" json:"user_id"`
	CreatedAt time.Time        `db:"created_at" json:"created_at"`
}
