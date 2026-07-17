package dto

import "vaccinework-api/domain"

type ScreeningAnswerInput struct {
	QuestionID uint    `json:"question_id" binding:"required"`
	Answer     bool    `json:"answer"`
	Remark     *string `json:"remark"`
}

type RegisterPortalRequest struct {
	Prefix            domain.Prefix       `json:"prefix" binding:"required"`
	FirstName         string              `json:"first_name" binding:"required"`
	LastName          string              `json:"last_name" binding:"required"`
	Sex               domain.Sex          `json:"sex" binding:"required"`
	PatientType       domain.PatientType  `json:"patient_type" binding:"required"`
	DocumentType      domain.DocumentType `json:"document_type" binding:"required"`
	IDCard            *string             `json:"id_card"`
	PassportID        *string             `json:"passport_id"`
	Age               int                 `json:"age"`
	TelNo             string              `json:"tel_no" binding:"required"`
	UnderlyingDisease *string             `json:"underlying_disease"`
	Address           *string             `json:"address"`
	ZipCode           *string             `json:"zip_code"`

	// ShotDate is the actual vaccination date, format "2006-01-02".
	ShotDate string `json:"shot_date" binding:"required"`

	// VaccineID/LotID are optional — if omitted, the service auto-picks
	// the oldest lot with stock (FIFO).
	VaccineID *uint `json:"vaccine_id"`
	LotID     *uint `json:"lot_id"`

	Answers []ScreeningAnswerInput `json:"answers" binding:"required,len=8,dive"`
}

type RegisterPortalResponse struct {
	PatientID         uint `json:"patient_id"`
	ScreeningRecordID uint `json:"screening_record_id"`
	VaccinationID     uint `json:"vaccination_id"`
}
