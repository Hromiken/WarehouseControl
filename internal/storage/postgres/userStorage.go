package postgres

import (
	"WarehouseControl/internal/storage/entity"
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
)

type UserStorage struct {
	db *sql.DB
}

func NewUserStorage(db *sql.DB) *UserStorage {
	return &UserStorage{db: db}
}

func (s *UserStorage) Create(ctx context.Context, user entity.User) (*entity.User, error) {
	query := `
INSERT INTO wb.users (username, password_hash, role)
VALUES ($1, $2, $3)
RETURNING id
`

	err := s.db.QueryRowContext(
		ctx,
		query,
		user.Username,
		user.PasswordHash,
		user.Role,
	).Scan(&user.ID)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *UserStorage) GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	query := `
SELECT id, username, password_hash, role
FROM wb.users
WHERE id = $1
`

	var u entity.User
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&u.ID,
		&u.Username,
		&u.PasswordHash,
		&u.Role,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, entity.ErrUserNotFound
		}
		return nil, err
	}

	return &u, nil
}

func (s *UserStorage) GetByUsername(ctx context.Context, username string) (*entity.User, error) {
	query := `
SELECT id, username, password_hash, role
FROM wb.users
WHERE username = $1
`

	var u entity.User
	err := s.db.QueryRowContext(ctx, query, username).Scan(
		&u.ID,
		&u.Username,
		&u.PasswordHash,
		&u.Role,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, entity.ErrUserNotFound
		}
		return nil, err
	}

	return &u, nil
}

func (s *UserStorage) List(ctx context.Context) ([]entity.User, error) {
	query := `
SELECT id, username, role
FROM wb.users
ORDER BY created_at DESC
`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []entity.User
	for rows.Next() {
		var u entity.User
		err = rows.Scan(
			&u.ID,
			&u.Username,
			&u.Role,
		)
		if err != nil {
			return nil, err
		}
		result = append(result, u)
	}

	return result, nil
}

func (s *UserStorage) Delete(ctx context.Context, id uuid.UUID) error {

	result, err := s.db.ExecContext(
		ctx,
		`DELETE FROM wb.users WHERE id = $1`,
		id,
	)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return entity.ErrUserNotFound
	}

	return nil
}
