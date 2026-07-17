package dto

type CreateVaccineRequest struct {
	VaccineName string `json:"vaccine_name" binding:"required"`
}

type CreateVaccineResponse struct {
	VaccineID uint `json:"vaccine_id"`
}

type CreateVaccineLotRequest struct {
	LotNumber       string `json:"lot_number" binding:"required"`
	InitialQuantity int    `json:"initial_quantity" binding:"required,gt=0"`
}

type CreateVaccineLotResponse struct {
	LotID uint `json:"lot_id"`
}
