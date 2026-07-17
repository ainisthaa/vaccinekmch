package repository

import (
	"context"

	"gorm.io/gorm"

	"vaccinework-api/domain"
)

type PatientRepository interface {
	Create(ctx context.Context, tx *gorm.DB, p *domain.Patient) error
	FindByID(ctx context.Context, patientID uint) (*domain.Patient, error)
	// Search matches id_card, passport_id, first_name, last_name, or tel_no
	// against query (partial match) and returns a page of results plus the
	// total match count (for pagination).
	Search(ctx context.Context, query string, limit, offset int) ([]domain.Patient, int64, error)
	FindByIDCard(ctx context.Context, idCard string) (*domain.Patient, error)
	// BindLineID sets Patient.line_id for the LINE miniapp identity binding
	// flow, once a matching Patient is found by id_card.
	BindLineID(ctx context.Context, patientID uint, lineID string) error
}
