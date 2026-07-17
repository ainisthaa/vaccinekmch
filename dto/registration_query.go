package dto

// RegistrationSummary is one row in the search/list results.
type RegistrationSummary struct {
	PatientID    uint    `json:"patient_id"`
	Prefix       string  `json:"prefix"`
	FirstName    string  `json:"first_name"`
	LastName     string  `json:"last_name"`
	DocumentType string  `json:"document_type"`
	IDCard       *string `json:"id_card"`
	PassportID   *string `json:"passport_id"`
	TelNo        string  `json:"tel_no"`
	PatientType  string  `json:"patient_type"`
	ShotDate     *string `json:"shot_date"`
}

type RegistrationListResponse struct {
	Total int64                 `json:"total"`
	Page  int                   `json:"page"`
	Limit int                   `json:"limit"`
	Items []RegistrationSummary `json:"items"`
}

// ScreeningAnswerDetail pairs an answer with its question text, so the
// portal can render the full submitted questionnaire without a second
// lookup.
type ScreeningAnswerDetail struct {
	QuestionID   uint    `json:"question_id"`
	QuestionText string  `json:"question_text"`
	Answer       bool    `json:"answer"`
	Remark       *string `json:"remark"`
}

type RegistrationDetail struct {
	PatientID         uint    `json:"patient_id"`
	Prefix            string  `json:"prefix"`
	FirstName         string  `json:"first_name"`
	LastName          string  `json:"last_name"`
	Sex               string  `json:"sex"`
	PatientType       string  `json:"patient_type"`
	DocumentType      string  `json:"document_type"`
	IDCard            *string `json:"id_card"`
	PassportID        *string `json:"passport_id"`
	Age               *int    `json:"age"`
	TelNo             string  `json:"tel_no"`
	UnderlyingDisease *string `json:"underlying_disease"`
	Address           *string `json:"address"`
	ZipCode           *string `json:"zip_code"`

	ShotDate    *string `json:"shot_date"`
	VaccineName *string `json:"vaccine_name"`
	LotNumber   *string `json:"lot_number"`

	Answers []ScreeningAnswerDetail `json:"answers"`
}
