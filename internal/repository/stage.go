package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/wont1k/job-tracker/internal/models"

	"github.com/jmoiron/sqlx"
)

type StageStore struct {
	db *sqlx.DB
}

func NewStageStore(db *sqlx.DB) *StageStore {
	return &StageStore{db: db}
}

func (s *StageStore) CreateAndUpdateStage(input models.CreateStageInput, applicationID, userID int, validateTransition func(models.Status, models.Status) error) (*models.Stage, error) {
	tx, err := s.db.Beginx()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var currentStatus models.Status
	err = tx.Get(&currentStatus,
		`SELECT status FROM applications WHERE id = $1 AND user_id = $2 FOR UPDATE`,
		applicationID, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	nextStatus := models.Status(input.Type)
	if err := validateTransition(currentStatus, nextStatus); err != nil {
		return nil, err
	}

	var stage models.Stage
	err = tx.QueryRowx(
		`INSERT INTO stages (application_id, type, date, notes) VALUES ($1, $2, $3, $4) RETURNING *`,
		applicationID, input.Type, input.Date, input.Notes,
	).StructScan(&stage)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(
		`UPDATE applications SET status = $1, updated_at = NOW() WHERE id = $2 AND user_id = $3`,
		nextStatus, applicationID, userID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &stage, nil
}

func (s *StageStore) Delete(id int) error {
	query := `DELETE FROM stages WHERE id = $1`
	result, err := s.db.Exec(query, id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("stage with id %d not found", id)
	}
	return nil
}
