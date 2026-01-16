package postgres

import (
	"WarehouseControl/internal/storage/entity"
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
)

type ItemHistoryStorage struct {
	db *sql.DB
}

func NewItemHistoryStorage(db *sql.DB) *ItemHistoryStorage {
	return &ItemHistoryStorage{db: db}
}

// GetByID - получить одну запись истории по id.
func (s *ItemHistoryStorage) GetByID(ctx context.Context, id uuid.UUID) (*entity.ItemHistory, error) {
	query := `
SELECT h.id, h.item_id, h.action, h.old_value, h.new_value, h.user_id, u.username, h.created_at
FROM wb.item_history h
LEFT JOIN wb.users u ON h.user_id = u.id
WHERE h.item_id = $1
ORDER BY h.created_at DESC;

`
	var h entity.ItemHistory

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&h.ID,
		&h.ItemID,
		&h.Action,
		&h.OldValue,
		&h.NewValue,
		&h.UserID,
		&h.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, entity.ErrItemHistoryNotFound
		}
		return nil, err
	}

	return &h, nil
}

// GetByItemID - получить всю историю по предмету.
func (s *ItemHistoryStorage) GetByItemID(ctx context.Context, itemID uuid.UUID) ([]entity.ItemHistory, error) {
	query := `
SELECT id, item_id, action, old_value, new_value, user_id, created_at
FROM wb.item_history
WHERE item_id = $1
ORDER BY created_at DESC
`

	rows, err := s.db.QueryContext(ctx, query, itemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []entity.ItemHistory

	for rows.Next() {
		var h entity.ItemHistory
		err = rows.Scan(
			&h.ID,
			&h.ItemID,
			&h.Action,
			&h.OldValue,
			&h.NewValue,
			&h.UserID,
			&h.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		result = append(result, h)
	}

	return result, nil
}

// GetByUserID - получить историю действий пользователя.
func (s *ItemHistoryStorage) GetByUserID(ctx context.Context, userID uuid.UUID) ([]entity.ItemHistory, error) {
	query := `
SELECT id, item_id, action, old_value, new_value, user_id, created_at
FROM wb.item_history
WHERE user_id = $1
ORDER BY created_at DESC
`

	rows, err := s.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []entity.ItemHistory

	for rows.Next() {
		var h entity.ItemHistory
		err = rows.Scan(
			&h.ID,
			&h.ItemID,
			&h.Action,
			&h.OldValue,
			&h.NewValue,
			&h.UserID,
			&h.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		result = append(result, h)
	}

	return result, nil
}

// GetByItemIDWithPagination - история по предмету с пагинацией.
func (s *ItemHistoryStorage) GetByItemIDWithPagination(
	ctx context.Context,
	itemID uuid.UUID,
	limit int,
	offset int,
) ([]entity.ItemHistory, error) {

	query := `
SELECT id, item_id, action, old_value, new_value, user_id, created_at
FROM wb.item_history
WHERE item_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3
`

	rows, err := s.db.QueryContext(ctx, query, itemID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []entity.ItemHistory
	for rows.Next() {
		var h entity.ItemHistory
		err = rows.Scan(
			&h.ID,
			&h.ItemID,
			&h.Action,
			&h.OldValue,
			&h.NewValue,
			&h.UserID,
			&h.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		result = append(result, h)
	}

	return result, nil
}
