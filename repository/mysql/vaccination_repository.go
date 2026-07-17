package mysql

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"vaccinework-api/domain"
	"vaccinework-api/repository"
)

var _ repository.VaccinationRepository = (*MySQLVaccinationRepository)(nil)

type MySQLVaccinationRepository struct{ db *gorm.DB }

func NewMySQLVaccinationRepository(db *gorm.DB) *MySQLVaccinationRepository {
	return &MySQLVaccinationRepository{db: db}
}

func (r *MySQLVaccinationRepository) Create(ctx context.Context, tx *gorm.DB, v *domain.VaccinationRecord) error {
	v.CreatedAt = time.Now()
	return tx.WithContext(ctx).Create(v).Error
}

func (r *MySQLVaccinationRepository) FindLatestByPatientID(ctx context.Context, patientID uint) (*domain.VaccinationRecord, error) {
	var v domain.VaccinationRecord
	err := r.db.WithContext(ctx).
		Where("patient_id = ?", patientID).
		Order("vaccination_id DESC").
		First(&v).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &v, err
}
