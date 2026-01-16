package postgres

import (
	"WarehouseControl/internal/storage/entity"
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type ItemStorage struct {
	db *sql.DB
}

func NewItemStorage(db *sql.DB) *ItemStorage {
	return &ItemStorage{db: db}
}

// CreateItem - создать предмет.
func (w *ItemStorage) CreateItem(ctx context.Context, item entity.Item, userID uuid.UUID) (*entity.Item, error) {
	query := `INSERT INTO wb.items (name, description, quantity) VALUES ($1, $2, $3) RETURNING id, created_at`

	tx, err := w.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if err = setCurrentUser(tx, ctx, userID); err != nil {
		return nil, err
	}

	err = tx.QueryRowContext(ctx, query, item.Name, item.Description, item.Quantity).Scan(&item.ID, &item.CreatedAt)
	if err != nil {
		return nil, err
	}
	err = tx.Commit()
	if err != nil {
		return nil, err
	}

	return &item, nil
}

// GetItem - получить предмет по id.
func (w *ItemStorage) GetItem(ctx context.Context, id uuid.UUID) (*entity.Item, error) {
	query := `SELECT id, name, description, quantity, created_at, updated_at FROM wb.items WHERE id = $1`
	row := w.db.QueryRowContext(ctx, query, id)

	var i entity.Item
	err := row.Scan(&i.ID, &i.Name, &i.Description, &i.Quantity, &i.CreatedAt, &i.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, entity.ErrItemNotFound
		}
		return nil, err
	}

	return &i, nil
}

// GetAllItems - получить все предметы.
func (w *ItemStorage) GetAllItems(ctx context.Context) ([]entity.Item, error) {
	query := `SELECT id, name, description, quantity, created_at, updated_at FROM wb.items ORDER BY created_at DESC`

	rows, err := w.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []entity.Item
	for rows.Next() {
		var i entity.Item
		err = rows.Scan(&i.ID, &i.Name, &i.Description, &i.Quantity, &i.CreatedAt, &i.UpdatedAt)
		if err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, nil
}

// UpdateItem - обновить поля предмета.
func (w *ItemStorage) UpdateItem(ctx context.Context, item *entity.Item, userID uuid.UUID) (*entity.Item, error) {
	query := `UPDATE wb.items
SET name = $1, description = $2, quantity = $3 WHERE id = $4`

	tx, err := w.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if err = setCurrentUser(tx, ctx, userID); err != nil {
		return nil, err
	}

	result, err := tx.ExecContext(ctx, query, item.Name, item.Description, item.Quantity, item.ID)
	if err != nil {
		return nil, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if rowsAffected == 0 {
		return nil, entity.ErrNoRowsAffected
	}

	err = tx.Commit()
	if err != nil {
		return nil, err
	}

	return item, nil
}

// DeleteItem - удалить предмет.
func (w *ItemStorage) DeleteItem(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	tx, err := w.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err = setCurrentUser(tx, ctx, userID); err != nil {
		return err
	}

	result, err := tx.ExecContext(ctx, `DELETE FROM wb.items WHERE id = $1`, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return entity.ErrNoRowsAffected
	}

	return tx.Commit()
}

func setCurrentUser(tx *sql.Tx, ctx context.Context, userID uuid.UUID) error {
	if userID == uuid.Nil {
		return errors.New("empty userID")
	}

	query := fmt.Sprintf(
		`SET LOCAL app.current_user_id = %s`,
		pq.QuoteLiteral(userID.String()),
	)

	_, err := tx.ExecContext(ctx, query)
	return err
}
