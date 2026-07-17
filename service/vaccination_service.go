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

var ErrPatientNotFound = errors.New("vaccination record: patient not found")

type VaccinationService struct {
	db              *gorm.DB
	patientRepo     repository.PatientRepository
	vaccineRepo     repository.VaccineRepository
	vaccinationRepo repository.VaccinationRepository
}

func NewVaccinationService(
	db *gorm.DB,
	patientRepo repository.PatientRepository,
	vaccineRepo repository.VaccineRepository,
	vaccinationRepo repository.VaccinationRepository,
) *VaccinationService {
	return &VaccinationService{
		db:              db,
		patientRepo:     patientRepo,
		vaccineRepo:     vaccineRepo,
		vaccinationRepo: vaccinationRepo,
	}
}

// CreateRecord records a vaccination dose against a specific, staff-chosen
// lot (no auto-FIFO here — the caller always knows exactly which lot they
// administered).
func (s *VaccinationService) CreateRecord(ctx context.Context, req dto.CreateVaccinationRecordRequest) (*dto.CreateVaccinationRecordResponse, error) {
	shotDate, err := time.Parse("2006-01-02", req.ShotDate)
	if err != nil {
		return nil, fmt.Errorf("invalid shot_date: %w", err)
	}

	patient, err := s.patientRepo.FindByID(ctx, req.PatientID)
	if err != nil {
		return nil, err
	}
	if patient == nil {
		return nil, ErrPatientNotFound
	}

	var resp dto.CreateVaccinationRecordResponse

	err = s.db.Transaction(func(tx *gorm.DB) error {
		lot, err := s.vaccineRepo.FindAvailableLot(ctx, tx, nil, &req.LotID)
		if err != nil {
			return fmt.Errorf("find lot: %w", err)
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

		resp = dto.CreateVaccinationRecordResponse{VaccinationID: vaccination.VaccinationID}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &resp, nil
}
