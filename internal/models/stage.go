package models

import "time"

type StageType string
type StageResult string

const (
	ResultPending StageResult = "pending"
	ResultPassed  StageResult = "passed"
	ResultFailed  StageResult = "failed"

	StageScreening StageType = "screening"
	StageTechnical StageType = "technical"
	StageFinal     StageType = "final"
)

type Stage struct {
	ID            int         `json:"id" db:"id"`
	ApplicationID int         `json:"application_id" db:"application_id"`
	Type          StageType   `json:"type" db:"type"`
	Date          time.Time   `json:"date" db:"date"`
	Result        StageResult `json:"result" db:"result"`
	Notes         string      `json:"notes" db:"notes"`
}

type CreateStageInput struct {
	Type  string `json:"type"`
	Date  string `json:"date"`
	Notes string `json:"notes"`
}

func (s StageType) IsValid() bool {
	switch s {
	case "screening", "technical", "final":
		return true
	default:
		return false
	}
}
