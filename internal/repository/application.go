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

func (s *ApplicationStore) GetAll() ([]models.Application, error) {
	applications := []models.Application{}
	query := `SELECT * FROM applications ORDER BY id DESC`
	err := s.db.Select(&applications, query)
	if err != nil {
		return nil, err
	}
	return applications, nil
}

func (s *ApplicationStore) GetById(id int) (*models.Application, error) {
	var application models.Application

	query := `SELECT * FROM applications WHERE id = $1`
	err := s.db.Get(&application, query, id)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("%d: %w", id, models.ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	return &application, nil
}

func (s *ApplicationStore) Create(input models.CreateApplicationInput) (*models.Application, error) {
	var application models.Application

	query := `INSERT INTO applications (company, position, vacancy, vacancy_url, salary_min, salary_max) VALUES ($1, $2, $3, $4, $5, $6) RETURNING *`

	err := s.db.QueryRowx(query, input.Company, input.Position, input.Vacancy, input.VacancyURL, input.SalaryMin, input.SalaryMax).StructScan(&application)
	if err != nil {
		return nil, err
	}

	return &application, nil
}

func (s *ApplicationStore) Update(application models.Application) (*models.Application, error) {
	var updated models.Application

	query := `UPDATE applications SET position = $1, salary_min = $2, salary_max = $3, status = $4, updated_at = NOW() WHERE id = $5 RETURNING *`

	err := s.db.QueryRowx(query, application.Position, application.SalaryMin, application.SalaryMax, application.Status, application.ID).StructScan(&updated)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("%d: %w", application.ID, models.ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

func (s *ApplicationStore) Delete(id int) error {
	query := `DELETE FROM applications WHERE id = $1`
	result, err := s.db.Exec(query, id)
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
