package mysql

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"vaccinework-api/domain"
	"vaccinework-api/repository"
)

var _ repository.ScreeningRepository = (*MySQLScreeningRepository)(nil)

type MySQLScreeningRepository struct{ db *gorm.DB }

func NewMySQLScreeningRepository(db *gorm.DB) *MySQLScreeningRepository {
	return &MySQLScreeningRepository{db: db}
}

func (r *MySQLScreeningRepository) ListActiveQuestions(ctx context.Context) ([]domain.ScreeningQuestion, error) {
	var qs []domain.ScreeningQuestion
	err := r.db.WithContext(ctx).
		Where("is_active = ?", true).
		Order("display_order ASC").
		Find(&qs).Error
	return qs, err
}

func (r *MySQLScreeningRepository) CreateRecord(ctx context.Context, tx *gorm.DB, rec *domain.ScreeningRecord) error {
	rec.CreatedAt = time.Now()
	return tx.WithContext(ctx).Create(rec).Error
}

func (r *MySQLScreeningRepository) CreateAnswers(ctx context.Context, tx *gorm.DB, answers []domain.ScreeningAnswer) error {
	now := time.Now()
	for i := range answers {
		answers[i].CreatedAt = now
	}
	return tx.WithContext(ctx).Create(&answers).Error
}

func (r *MySQLScreeningRepository) FindQuestionsByIDs(ctx context.Context, questionIDs []uint) ([]domain.ScreeningQuestion, error) {
	var qs []domain.ScreeningQuestion
	if len(questionIDs) == 0 {
		return qs, nil
	}
	err := r.db.WithContext(ctx).Where("question_id IN ?", questionIDs).Find(&qs).Error
	return qs, err
}

func (r *MySQLScreeningRepository) FindLatestRecordByPatientID(ctx context.Context, patientID uint) (*domain.ScreeningRecord, error) {
	var rec domain.ScreeningRecord
	err := r.db.WithContext(ctx).
		Where("patient_id = ?", patientID).
		Order("record_id DESC").
		First(&rec).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &rec, err
}

func (r *MySQLScreeningRepository) FindAnswersByRecordID(ctx context.Context, recordID uint) ([]domain.ScreeningAnswer, error) {
	var answers []domain.ScreeningAnswer
	err := r.db.WithContext(ctx).
		Where("record_id = ?", recordID).
		Order("question_id ASC").
		Find(&answers).Error
	return answers, err
}
