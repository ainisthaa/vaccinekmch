package mysql

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"vaccinework-api/domain"
	"vaccinework-api/repository"
)

var _ repository.VaccineRepository = (*MySQLVaccineRepository)(nil)

type MySQLVaccineRepository struct{ db *gorm.DB }

func NewMySQLVaccineRepository(db *gorm.DB) *MySQLVaccineRepository {
	return &MySQLVaccineRepository{db: db}
}

func (r *MySQLVaccineRepository) FindAvailableLot(ctx context.Context, tx *gorm.DB, vaccineID *uint, lotID *uint) (*domain.VaccineLot, error) {
	q := tx.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("remaining_quantity > 0")

	if lotID != nil {
		q = q.Where("lot_id = ?", *lotID)
	}
	if vaccineID != nil {
		q = q.Where("vaccine_id = ?", *vaccineID)
	}

	var lot domain.VaccineLot
	err := q.Order("lot_id ASC").First(&lot).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &lot, err
}

func (r *MySQLVaccineRepository) FindLotByID(ctx context.Context, lotID uint) (*domain.VaccineLot, error) {
	var lot domain.VaccineLot
	err := r.db.WithContext(ctx).First(&lot, "lot_id = ?", lotID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &lot, err
}

func (r *MySQLVaccineRepository) FindVaccineByID(ctx context.Context, vaccineID uint) (*domain.Vaccine, error) {
	var v domain.Vaccine
	err := r.db.WithContext(ctx).First(&v, "vaccine_id = ?", vaccineID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &v, err
}

func (r *MySQLVaccineRepository) CreateVaccine(ctx context.Context, v *domain.Vaccine) error {
	v.CreatedAt = time.Now()
	return r.db.WithContext(ctx).Create(v).Error
}

func (r *MySQLVaccineRepository) CreateLot(ctx context.Context, lot *domain.VaccineLot) error {
	lot.CreatedAt = time.Now()
	return r.db.WithContext(ctx).Create(lot).Error
}

func (r *MySQLVaccineRepository) DecrementLotQuantity(ctx context.Context, tx *gorm.DB, lotID uint) error {
	result := tx.WithContext(ctx).
		Model(&domain.VaccineLot{}).
		Where("lot_id = ? AND remaining_quantity > 0", lotID).
		UpdateColumn("remaining_quantity", gorm.Expr("remaining_quantity - 1"))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return repository.ErrNoStock
	}
	return nil
}
