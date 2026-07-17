package dto

// LineRegisterVaccineRequest is submitted from the LINE miniapp's
// register-vaccine page. EmployeeNo/TelNo are collected on the form but are
// not currently persisted anywhere — only IDCard is used to look up the
// Patient, and LineID gets bound onto that Patient when found.
type LineRegisterVaccineRequest struct {
	IDCard     string `json:"id_card" binding:"required"`
	EmployeeNo string `json:"employee_no" binding:"required"`
	TelNo      string `json:"tel_no" binding:"required"`
	LineID     string `json:"line_id" binding:"required"`
}

type LineRegisterVaccineResponse struct {
	Found     bool  `json:"found"`
	PatientID *uint `json:"patient_id,omitempty"`
}
