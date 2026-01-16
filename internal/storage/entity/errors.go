package entity

import "errors"

var (
	ErrItemNotFound        = errors.New("item not found")
	ErrNoRowsAffected      = errors.New("no rows affected")
	ErrItemHistoryNotFound = errors.New("item history not found")
	ErrUserNotFound        = errors.New("user not found")
)
