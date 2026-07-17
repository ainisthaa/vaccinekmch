package dto

type ScreeningQuestionResponse struct {
	QuestionID   uint   `json:"question_id"`
	QuestionText string `json:"question_text"`
	DisplayOrder int    `json:"display_order"`
}
