package service

import (
	"context"

	"vaccinework-api/dto"
	"vaccinework-api/repository"
)

type LineRegisterService struct {
	patientRepo repository.PatientRepository
}

func NewLineRegisterService(patientRepo repository.PatientRepository) *LineRegisterService {
	return &LineRegisterService{patientRepo: patientRepo}
}

// RegisterVaccine looks up a Patient (created via the web portal) by id_card.
// If found, it binds the LINE identity onto that Patient and reports found.
// If not found, it reports not-found so the miniapp can route to
// check-vaccine instead.
func (s *LineRegisterService) RegisterVaccine(ctx context.Context, req dto.LineRegisterVaccineRequest) (*dto.LineRegisterVaccineResponse, error) {
	patient, err := s.patientRepo.FindByIDCard(ctx, req.IDCard)
	if err != nil {
		return nil, err
	}
	if patient == nil {
		return &dto.LineRegisterVaccineResponse{Found: false}, nil
	}

	if err := s.patientRepo.BindLineID(ctx, patient.PatientID, req.LineID); err != nil {
		return nil, err
	}

	return &dto.LineRegisterVaccineResponse{Found: true, PatientID: &patient.PatientID}, nil
}
