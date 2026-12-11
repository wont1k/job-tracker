package repository

import (
	"database/sql"
	"fmt"

	"github.com/wont1k/job-tracker/internal/models"

	"github.com/jmoiron/sqlx"
)

type ApplicationStore struct {
	db *sqlx.DB
}

func NewApplicationStore(db *sqlx.DB) *ApplicationStore {
	return &ApplicationStore{db: db}
}

func (s *ApplicationStore) GetAll(userID int, status string) ([]models.Application, error) {
	applications := []models.Application{}
	query := `SELECT * FROM applications WHERE user_id = $1`
	args := []any{userID}

	if status != "" {
		query += ` AND status = $2`
		args = append(args, status)
	}
	query += ` ORDER BY id DESC`

	err := s.db.Select(&applications, query, args...)
	if err != nil {
		return nil, err
	}
	return applications, nil
}

func (s *ApplicationStore) GetById(id int, userID int) (*models.Application, error) {
	var application models.Application

	query := `SELECT * FROM applications WHERE id = $1 AND user_id = $2`
	err := s.db.Get(&application, query, id, userID)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("%d: %w", id, models.ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	return &application, nil
}

func (s *ApplicationStore) Create(input models.CreateApplicationInput, userID int) (*models.Application, error) {
	var application models.Application

	query := `INSERT INTO applications (company, position, user_id,vacancy, vacancy_url, salary_min, salary_max) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING *`

	err := s.db.QueryRowx(query, input.Company, input.Position, userID, input.Vacancy, input.VacancyURL, input.SalaryMin, input.SalaryMax).StructScan(&application)
	if err != nil {
		return nil, err
	}

	return &application, nil
}

func (s *ApplicationStore) Update(application models.Application, userID int, expectedStatus models.Status) (*models.Application, error) {
	var updated models.Application

	query := `UPDATE applications SET position = $1, salary_min = $2, salary_max = $3, status = $4, updated_at = NOW() WHERE id = $5 AND user_id = $6 AND status = $7 RETURNING *`

	err := s.db.QueryRowx(query, application.Position, application.SalaryMin, application.SalaryMax, application.Status, application.ID, userID, expectedStatus).StructScan(&updated)
	if err == sql.ErrNoRows {
		if _, lookupErr := s.GetById(application.ID, userID); lookupErr != nil {
			return nil, lookupErr
		}
		return nil, fmt.Errorf("%w: application status changed, retry the request", models.ErrValidation)
	}
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

func (s *ApplicationStore) Delete(id int, userID int) error {
	query := `DELETE FROM applications WHERE id = $1 AND user_id = $2`
	result, err := s.db.Exec(query, id, userID)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("%d: %w", id, models.ErrNotFound)
	}
	return nil
}
