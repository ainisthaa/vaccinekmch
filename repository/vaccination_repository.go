package repository

import (
	"context"

	"gorm.io/gorm"

	"vaccinework-api/domain"
)

type VaccinationRepository interface {
	Create(ctx context.Context, tx *gorm.DB, v *domain.VaccinationRecord) error
	// FindLatestByPatientID returns the most recent vaccination record for a
	// patient, or (nil, nil) if none exists.
	FindLatestByPatientID(ctx context.Context, patientID uint) (*domain.VaccinationRecord, error)
}
