package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"vaccinework-api/domain"
	"vaccinework-api/dto"
	"vaccinework-api/repository"
)

const createdBySystem = "portal"

var ErrInvalidDocument = errors.New("register: exactly one of id_card or passport_id must be provided, matching document_type")

type RegisterService struct {
	db              *gorm.DB
	patientRepo     repository.PatientRepository
	screeningRepo   repository.ScreeningRepository
	vaccineRepo     repository.VaccineRepository
	vaccinationRepo repository.VaccinationRepository
}

func NewRegisterService(
	db *gorm.DB,
	patientRepo repository.PatientRepository,
	screeningRepo repository.ScreeningRepository,
	vaccineRepo repository.VaccineRepository,
	vaccinationRepo repository.VaccinationRepository,
) *RegisterService {
	return &RegisterService{
		db:              db,
		patientRepo:     patientRepo,
		screeningRepo:   screeningRepo,
		vaccineRepo:     vaccineRepo,
		vaccinationRepo: vaccinationRepo,
	}
}

func (s *RegisterService) RegisterPortal(ctx context.Context, req dto.RegisterPortalRequest) (*dto.RegisterPortalResponse, error) {
	if err := validateDocument(req); err != nil {
		return nil, err
	}

	shotDate, err := time.Parse("2006-01-02", req.ShotDate)
	if err != nil {
		return nil, fmt.Errorf("invalid shot_date: %w", err)
	}

	var resp dto.RegisterPortalResponse

	err = s.db.Transaction(func(tx *gorm.DB) error {
		age := req.Age
		patient := &domain.Patient{
			DocumentType:      req.DocumentType,
			IDCard:            req.IDCard,
			PassportID:        req.PassportID,
			PatientType:       req.PatientType,
			Sex:               req.Sex,
			Prefix:            req.Prefix,
			FirstName:         req.FirstName,
			LastName:          req.LastName,
			TelNo:             req.TelNo,
			UnderlyingDisease: req.UnderlyingDisease,
			Age:               &age,
			Address:           req.Address,
			ZipCode:           req.ZipCode,
			CreatedBy:         createdBySystem,
		}
		if err := s.patientRepo.Create(ctx, tx, patient); err != nil {
			return fmt.Errorf("create patient: %w", err)
		}

		record := &domain.ScreeningRecord{
			PatientID: patient.PatientID,
			CreatedBy: createdBySystem,
		}
		if err := s.screeningRepo.CreateRecord(ctx, tx, record); err != nil {
			return fmt.Errorf("create screening record: %w", err)
		}

		answers := make([]domain.ScreeningAnswer, 0, len(req.Answers))
		for _, a := range req.Answers {
			answers = append(answers, domain.ScreeningAnswer{
				RecordID:   record.RecordID,
				QuestionID: a.QuestionID,
				Answer:     a.Answer,
				Remark:     a.Remark,
				CreatedBy:  createdBySystem,
			})
		}
		if err := s.screeningRepo.CreateAnswers(ctx, tx, answers); err != nil {
			return fmt.Errorf("create screening answers: %w", err)
		}

		lot, err := s.vaccineRepo.FindAvailableLot(ctx, tx, req.VaccineID, req.LotID)
		if err != nil {
			return fmt.Errorf("find available lot: %w", err)
		}
		if lot == nil {
			return repository.ErrNoStock
		}

		if err := s.vaccineRepo.DecrementLotQuantity(ctx, tx, lot.LotID); err != nil {
			return err
		}

		vaccination := &domain.VaccinationRecord{
			PatientID: patient.PatientID,
			LotID:     lot.LotID,
			ShotDate:  shotDate,
			CreatedBy: createdBySystem,
		}
		if err := s.vaccinationRepo.Create(ctx, tx, vaccination); err != nil {
			return fmt.Errorf("create vaccination record: %w", err)
		}

		resp = dto.RegisterPortalResponse{
			PatientID:         patient.PatientID,
			ScreeningRecordID: record.RecordID,
			VaccinationID:     vaccination.VaccinationID,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

func validateDocument(req dto.RegisterPortalRequest) error {
	hasIDCard := req.IDCard != nil && *req.IDCard != ""
	hasPassport := req.PassportID != nil && *req.PassportID != ""

	if hasIDCard == hasPassport {
		return ErrInvalidDocument
	}
	if req.DocumentType == domain.DocumentTypeIDCard && !hasIDCard {
		return ErrInvalidDocument
	}
	if req.DocumentType == domain.DocumentTypePassport && !hasPassport {
		return ErrInvalidDocument
	}
	return nil
}
