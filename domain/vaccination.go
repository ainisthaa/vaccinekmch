package domain

import "time"

type VaccinationRecord struct {
	VaccinationID uint      `gorm:"column:vaccination_id;primaryKey;autoIncrement"`
	PatientID     uint      `gorm:"column:patient_id"`
	LotID         uint      `gorm:"column:lot_id"`
	ShotDate      time.Time `gorm:"column:shot_date"`

	CreatedAt time.Time  `gorm:"column:created_at"`
	CreatedBy string     `gorm:"column:created_by"`
	UpdatedAt *time.Time `gorm:"column:updated_at"`
	UpdatedBy *string    `gorm:"column:updated_by"`
	DeletedAt *time.Time `gorm:"column:deleted_at"`
	DeletedBy *string    `gorm:"column:deleted_by"`
}

func (VaccinationRecord) TableName() string {
	return "Vaccination_Record"
}
