package authorization

import (
	"WarehouseControl/internal/auth"
	"context"
	"errors"

	"github.com/google/uuid"
)

var (
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
)

func Auth(ctx context.Context) (uuid.UUID, string, error) {
	userID := auth.UserIDFromContext(ctx)
	role := auth.RoleFromContext(ctx)

	if userID == uuid.Nil || role == "" {
		return uuid.Nil, "", ErrUnauthorized
	}

	return userID, role, nil
}

func RequireRole(role string, allowed ...string) error {
	for _, r := range allowed {
		if role == r {
			return nil
		}
	}
	return ErrForbidden
}
