package service

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/wont1k/job-tracker/internal/models"
)

func validateRequiredText(name, value string, maxLength int) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%w: %s is required", models.ErrValidation, name)
	}
	if utf8.RuneCountInString(value) > maxLength {
		return fmt.Errorf("%w: %s cannot exceed %d characters", models.ErrValidation, name, maxLength)
	}
	return nil
}
