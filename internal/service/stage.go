package service

import (
	"fmt"
	"time"

	"github.com/wont1k/job-tracker/internal/models"
)

type StageRepository interface {
	CreateAndUpdateStage(input models.CreateStageInput, applicationID, userID int, validateTransition func(models.Status, models.Status) error) (*models.Stage, error)
}

type StageService struct {
	repo StageRepository
}

func NewStageService(repo StageRepository) *StageService {
	return &StageService{repo: repo}
}

func (s *StageService) CreateAndUpdateStage(input models.CreateStageInput, applicationId int, userID int) (*models.Stage, error) {
	if !models.StageType(input.Type).IsValid() {
		return nil, fmt.Errorf("%w: stage type is invalid", models.ErrValidation)
	}
	if _, err := time.Parse(time.RFC3339, input.Date); err != nil {
		return nil, fmt.Errorf("%w: date must be in RFC3339 format", models.ErrValidation)
	}

	return s.repo.CreateAndUpdateStage(input, applicationId, userID, validateStatusTransition)
}

func validateStatusTransition(current, next models.Status) error {
	if !current.IsValid() || !next.IsValid() {
		return fmt.Errorf("%w: application status is invalid", models.ErrValidation)
	}
	if current == models.StatusOffer || current == models.StatusRejected {
		return fmt.Errorf("%w: cannot change terminal status %s", models.ErrValidation, current)
	}
	if next == models.StatusRejected {
		return nil
	}

	order := map[models.Status]int{
		models.StatusApplied:   0,
		models.StatusScreening: 1,
		models.StatusTechnical: 2,
		models.StatusFinal:     3,
		models.StatusOffer:     4,
	}
	if order[next] <= order[current] {
		return fmt.Errorf("%w: status must move forward from %s to %s", models.ErrValidation, current, next)
	}
	return nil
}
