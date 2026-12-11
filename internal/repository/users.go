package repository

import (
	"database/sql"
	"errors"

	"github.com/lib/pq"
	"github.com/wont1k/job-tracker/internal/models"

	"github.com/jmoiron/sqlx"
)

type UsersStore struct {
	db *sqlx.DB
}

func NewUsersStore(db *sqlx.DB) *UsersStore {
	return &UsersStore{db: db}
}

func (s *UsersStore) Create(email, name, passwordHash string) (*models.Users, error) {
	var users models.Users

	query := `INSERT INTO users (name, email, password_hash) VALUES ($1, $2, $3) RETURNING *`

	err := s.db.QueryRowx(query, name, email, passwordHash).StructScan(&users)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return nil, models.ErrConflict
		}
		return nil, err
	}

	return &users, nil
}

func (s *UsersStore) GetByEmail(email string) (*models.Users, error) {
	var users models.Users

	query := `SELECT * FROM users WHERE email = $1`
	err := s.db.Get(&users, query, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}
	return &users, nil
}
