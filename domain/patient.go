package domain

import "time"

type DocumentType string

const (
	DocumentTypeIDCard   DocumentType = "id_card"
	DocumentTypePassport DocumentType = "passport"
)

type PatientType string

const (
	PatientTypeEmployee        PatientType = "employee"
	PatientTypeStudent         PatientType = "student"
	PatientTypeCompanyEmployee PatientType = "company_employee"
	PatientTypeExternal        PatientType = "external"
)

type Sex string

const (
	SexMale   Sex = "male"
	SexFemale Sex = "female"
)

type Prefix string

const (
	PrefixMr   Prefix = "นาย"
	PrefixMrs  Prefix = "นาง"
	PrefixMiss Prefix = "นางสาว"
)

type Patient struct {
	PatientID         uint         `gorm:"column:patient_id;primaryKey;autoIncrement"`
	DocumentType      DocumentType `gorm:"column:document_type"`
	IDCard            *string      `gorm:"column:id_card"`
	PassportID        *string      `gorm:"column:passport_id"`
	LineID            *string      `gorm:"column:line_id"`
	PatientType       PatientType  `gorm:"column:patient_type"`
	Sex               Sex          `gorm:"column:sex"`
	Prefix            Prefix       `gorm:"column:prefix"`
	FirstName         string       `gorm:"column:first_name"`
	LastName          string       `gorm:"column:last_name"`
	TelNo             string       `gorm:"column:tel_no"`
	Email             *string      `gorm:"column:email"`
	UnderlyingDisease *string      `gorm:"column:underlying_disease"`
	Age               *int         `gorm:"column:age"`
	Address           *string      `gorm:"column:address"`
	ZipCode           *string      `gorm:"column:zip_code"`

	CreatedAt time.Time  `gorm:"column:created_at"`
	CreatedBy string     `gorm:"column:created_by"`
	UpdatedAt *time.Time `gorm:"column:updated_at"`
	UpdatedBy *string    `gorm:"column:updated_by"`
	DeletedAt *time.Time `gorm:"column:deleted_at"`
	DeletedBy *string    `gorm:"column:deleted_by"`
}

func (Patient) TableName() string {
	return "Patient"
}
