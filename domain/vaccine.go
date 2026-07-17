package domain

import "time"

type Vaccine struct {
	VaccineID   uint   `gorm:"column:vaccine_id;primaryKey;autoIncrement"`
	VaccineName string `gorm:"column:vaccine_name"`

	CreatedAt time.Time  `gorm:"column:created_at"`
	CreatedBy string     `gorm:"column:created_by"`
	UpdatedAt *time.Time `gorm:"column:updated_at"`
	UpdatedBy *string    `gorm:"column:updated_by"`
	DeletedAt *time.Time `gorm:"column:deleted_at"`
	DeletedBy *string    `gorm:"column:deleted_by"`
}

func (Vaccine) TableName() string {
	return "Vaccine"
}

type VaccineLot struct {
	LotID             uint   `gorm:"column:lot_id;primaryKey;autoIncrement"`
	VaccineID         uint   `gorm:"column:vaccine_id"`
	LotNumber         string `gorm:"column:lot_number"`
	InitialQuantity   int    `gorm:"column:initial_quantity"`
	RemainingQuantity int    `gorm:"column:remaining_quantity"`

	CreatedAt time.Time  `gorm:"column:created_at"`
	CreatedBy string     `gorm:"column:created_by"`
	UpdatedAt *time.Time `gorm:"column:updated_at"`
	UpdatedBy *string    `gorm:"column:updated_by"`
	DeletedAt *time.Time `gorm:"column:deleted_at"`
	DeletedBy *string    `gorm:"column:deleted_by"`
}

func (VaccineLot) TableName() string {
	return "Vaccine_Lot"
}
