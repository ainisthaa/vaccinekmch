package dto

type CreateVaccinationRecordRequest struct {
	PatientID uint `json:"patient_id" binding:"required"`
	LotID     uint `json:"lot_id" binding:"required"`
	// ShotDate format "2006-01-02".
	ShotDate string `json:"shot_date" binding:"required"`
}

type CreateVaccinationRecordResponse struct {
	VaccinationID uint `json:"vaccination_id"`
}
