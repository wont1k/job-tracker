package service

import (
	"fmt"
	"math"

	"github.com/wont1k/job-tracker/internal/models"
)

type ApplicationRepository interface {
	GetAll(userID int, status string) ([]models.Application, error)
	GetById(id int, userID int) (*models.Application, error)
	Create(input models.CreateApplicationInput, userID int) (*models.Application, error)
	Update(application models.Application, userID int, expectedStatus models.Status) (*models.Application, error)
	Delete(id int, userID int) error
}

type ApplicationService struct {
	repo ApplicationRepository
}

func NewApplicationService(repo ApplicationRepository) *ApplicationService {
	return &ApplicationService{repo: repo}
}

func (s *ApplicationService) GetAll(userID int, status string) ([]models.Application, error) {
	if status != "" && !models.Status(status).IsValid() {
		return nil, models.ErrValidation
	}
	return s.repo.GetAll(userID, status)
}

func (s *ApplicationService) GetById(id int, userID int) (*models.Application, error) {
	return s.repo.GetById(id, userID)
}

func (s *ApplicationService) Create(input models.CreateApplicationInput, userID int) (*models.Application, error) {
	for _, field := range []struct{ name, value string }{
		{"company", input.Company}, {"position", input.Position}, {"vacancy", input.Vacancy},
	} {
		if err := validateRequiredText(field.name, field.value, 255); err != nil {
			return nil, err
		}
	}
	if err := validateSalary(input.SalaryMin, input.SalaryMax); err != nil {
		return nil, err
	}

	return s.repo.Create(input, userID)
}

func (s *ApplicationService) Update(id int, input models.UpdateApplicationInput, userID int) (*models.Application, error) {
	application, err := s.repo.GetById(id, userID)
	if err != nil {
		return nil, err
	}
	expectedStatus := application.Status

	if input.Position != nil {
		if err := validateRequiredText("position", *input.Position, 255); err != nil {
			return nil, err
		}
		application.Position = *input.Position
	}
	if input.SalaryMin != nil {
		application.SalaryMin = input.SalaryMin
	}
	if input.SalaryMax != nil {
		application.SalaryMax = input.SalaryMax
	}
	if err := validateSalary(application.SalaryMin, application.SalaryMax); err != nil {
		return nil, err
	}
	if input.Status != nil {
		if !input.Status.IsValid() {
			return nil, fmt.Errorf("%w: application status is invalid", models.ErrValidation)
		}
		if *input.Status != application.Status {
			if err := validateStatusTransition(application.Status, *input.Status); err != nil {
				return nil, err
			}
		}
		application.Status = *input.Status
	}
	return s.repo.Update(*application, userID, expectedStatus)
}

func (s *ApplicationService) Delete(id int, userID int) error {
	return s.repo.Delete(id, userID)
}

func validateSalary(salaryMin, salaryMax *int) error {
	if (salaryMin != nil && *salaryMin > math.MaxInt32) || (salaryMax != nil && *salaryMax > math.MaxInt32) {
		return fmt.Errorf("%w: salary cannot exceed %d", models.ErrValidation, math.MaxInt32)
	}
	if (salaryMin != nil && *salaryMin < 0) || (salaryMax != nil && *salaryMax < 0) {
		return fmt.Errorf("%w: salary cannot be negative", models.ErrValidation)
	}
	if salaryMin != nil && salaryMax != nil && *salaryMin > *salaryMax {
		return fmt.Errorf("%w: salary_min cannot exceed salary_max", models.ErrValidation)
	}
	return nil
}
