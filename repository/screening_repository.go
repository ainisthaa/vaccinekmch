package repository

import (
	"context"

	"gorm.io/gorm"

	"vaccinework-api/domain"
)

type ScreeningRepository interface {
	ListActiveQuestions(ctx context.Context) ([]domain.ScreeningQuestion, error)
	// FindQuestionsByIDs looks up questions regardless of is_active, so
	// historical answers still resolve to their original question text
	// even if that question was later deactivated.
	FindQuestionsByIDs(ctx context.Context, questionIDs []uint) ([]domain.ScreeningQuestion, error)
	CreateRecord(ctx context.Context, tx *gorm.DB, rec *domain.ScreeningRecord) error
	CreateAnswers(ctx context.Context, tx *gorm.DB, answers []domain.ScreeningAnswer) error
	// FindLatestRecordByPatientID returns the most recent screening record
	// for a patient, or (nil, nil) if none exists.
	FindLatestRecordByPatientID(ctx context.Context, patientID uint) (*domain.ScreeningRecord, error)
	FindAnswersByRecordID(ctx context.Context, recordID uint) ([]domain.ScreeningAnswer, error)
}
