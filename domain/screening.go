package domain

import "time"

type ScreeningQuestion struct {
	QuestionID   uint   `gorm:"column:question_id;primaryKey;autoIncrement"`
	QuestionText string `gorm:"column:question_text"`
	IsActive     bool   `gorm:"column:is_active"`
	DisplayOrder int    `gorm:"column:display_order"`

	CreatedAt time.Time  `gorm:"column:created_at"`
	CreatedBy string     `gorm:"column:created_by"`
	UpdatedAt *time.Time `gorm:"column:updated_at"`
	UpdatedBy *string    `gorm:"column:updated_by"`
	DeletedAt *time.Time `gorm:"column:deleted_at"`
	DeletedBy *string    `gorm:"column:deleted_by"`
}

func (ScreeningQuestion) TableName() string {
	return "Screening_Question"
}

type ScreeningRecord struct {
	RecordID  uint `gorm:"column:record_id;primaryKey;autoIncrement"`
	PatientID uint `gorm:"column:patient_id"`

	CreatedAt time.Time  `gorm:"column:created_at"`
	CreatedBy string     `gorm:"column:created_by"`
	UpdatedAt *time.Time `gorm:"column:updated_at"`
	UpdatedBy *string    `gorm:"column:updated_by"`
	DeletedAt *time.Time `gorm:"column:deleted_at"`
	DeletedBy *string    `gorm:"column:deleted_by"`
}

func (ScreeningRecord) TableName() string {
	return "Screening_Record"
}

type ScreeningAnswer struct {
	RecordID   uint    `gorm:"column:record_id;primaryKey"`
	QuestionID uint    `gorm:"column:question_id;primaryKey"`
	Answer     bool    `gorm:"column:answer"`
	Remark     *string `gorm:"column:remark"`

	CreatedAt time.Time  `gorm:"column:created_at"`
	CreatedBy string     `gorm:"column:created_by"`
	UpdatedAt *time.Time `gorm:"column:updated_at"`
	UpdatedBy *string    `gorm:"column:updated_by"`
	DeletedAt *time.Time `gorm:"column:deleted_at"`
	DeletedBy *string    `gorm:"column:deleted_by"`
}

func (ScreeningAnswer) TableName() string {
	return "Screening_Answer"
}
