package models

import "time"

type Status string

const (
	StatusApplied   Status = "applied"
	StatusScreening Status = "screening"
	StatusTechnical Status = "technical"
	StatusFinal     Status = "final"
	StatusOffer     Status = "offer"
	StatusRejected  Status = "rejected"
)

type Application struct {
	ID         int       `json:"id" db:"id"`
	Company    string    `json:"company" db:"company"`
	Position   string    `json:"position" db:"position"`
	Vacancy    string    `json:"vacancy" db:"vacancy"`
	VacancyURL string    `json:"vacancy_url" db:"vacancy_url"`
	SalaryMin  *int      `json:"salary_min" db:"salary_min"`
	SalaryMax  *int      `json:"salary_max" db:"salary_max"`
	Status     Status    `json:"status" db:"status"`
	UserID     int       `json:"user_id" db:"user_id"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}
type CreateApplicationInput struct {
	Company    string `json:"company"`
	Position   string `json:"position"`
	Vacancy    string `json:"vacancy"`
	VacancyURL string `json:"vacancy_url"`
	SalaryMin  *int   `json:"salary_min"`
	SalaryMax  *int   `json:"salary_max"`
}

type UpdateApplicationInput struct {
	Position  *string `json:"position"`
	SalaryMin *int    `json:"salary_min"`
	SalaryMax *int    `json:"salary_max"`
	Status    *Status `json:"status"`
}

func (s Status) IsValid() bool {
	switch s {
	case "applied", "screening", "technical",
		"final", "offer", "rejected":
		return true
	default:
		return false
	}
}
