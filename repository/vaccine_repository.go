package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"vaccinework-api/domain"
)

// ErrNoStock is returned when no vaccine lot has remaining_quantity > 0
// matching the requested vaccine/lot criteria.
var ErrNoStock = errors.New("vaccine lot: no stock available")

type VaccineRepository interface {
	// FindAvailableLot locks (SELECT ... FOR UPDATE) and returns the oldest
	// lot with remaining stock. If lotID is set, it looks up that specific
	// lot only. Else if vaccineID is set, it restricts the search to that
	// vaccine. Returns (nil, nil) if no matching lot has stock.
	FindAvailableLot(ctx context.Context, tx *gorm.DB, vaccineID *uint, lotID *uint) (*domain.VaccineLot, error)
	DecrementLotQuantity(ctx context.Context, tx *gorm.DB, lotID uint) error
	// FindLotByID and FindVaccineByID are plain (unlocked) lookups, used to
	// render vaccine/lot info for an already-created vaccination record.
	FindLotByID(ctx context.Context, lotID uint) (*domain.VaccineLot, error)
	FindVaccineByID(ctx context.Context, vaccineID uint) (*domain.Vaccine, error)
	// CreateVaccine and CreateLot are plain (admin-facing) creates — no
	// transaction needed since each is a single-row insert.
	CreateVaccine(ctx context.Context, v *domain.Vaccine) error
	CreateLot(ctx context.Context, lot *domain.VaccineLot) error
}
