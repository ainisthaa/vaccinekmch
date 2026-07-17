package mysql

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"vaccinework-api/domain"
	"vaccinework-api/repository"
)

var _ repository.PatientRepository = (*MySQLPatientRepository)(nil)

type MySQLPatientRepository struct{ db *gorm.DB }

func NewMySQLPatientRepository(db *gorm.DB) *MySQLPatientRepository {
	return &MySQLPatientRepository{db: db}
}

func (r *MySQLPatientRepository) Create(ctx context.Context, tx *gorm.DB, p *domain.Patient) error {
	p.CreatedAt = time.Now()
	return tx.WithContext(ctx).Create(p).Error
}

func (r *MySQLPatientRepository) FindByID(ctx context.Context, patientID uint) (*domain.Patient, error) {
	var p domain.Patient
	err := r.db.WithContext(ctx).First(&p, "patient_id = ?", patientID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &p, err
}

func (r *MySQLPatientRepository) FindByIDCard(ctx context.Context, idCard string) (*domain.Patient, error) {
	var p domain.Patient
	err := r.db.WithContext(ctx).First(&p, "id_card = ?", idCard).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &p, err
}

func (r *MySQLPatientRepository) BindLineID(ctx context.Context, patientID uint, lineID string) error {
	return r.db.WithContext(ctx).
		Model(&domain.Patient{}).
		Where("patient_id = ?", patientID).
		Update("line_id", lineID).Error
}

func (r *MySQLPatientRepository) Search(ctx context.Context, query string, limit, offset int) ([]domain.Patient, int64, error) {
	like := "%" + query + "%"
	scope := r.db.WithContext(ctx).Model(&domain.Patient{}).
		Where(
			"id_card LIKE ? OR passport_id LIKE ? OR first_name LIKE ? OR last_name LIKE ? OR tel_no LIKE ?",
			like, like, like, like, like,
		)

	var total int64
	if err := scope.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var patients []domain.Patient
	err := scope.Order("patient_id DESC").Limit(limit).Offset(offset).Find(&patients).Error
	if err != nil {
		return nil, 0, err
	}
	return patients, total, nil
}
