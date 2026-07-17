package service

import (
	"context"

	"vaccinework-api/dto"
	"vaccinework-api/repository"
)

const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)

type RegistrationQueryService struct {
	patientRepo     repository.PatientRepository
	screeningRepo   repository.ScreeningRepository
	vaccineRepo     repository.VaccineRepository
	vaccinationRepo repository.VaccinationRepository
}

func NewRegistrationQueryService(
	patientRepo repository.PatientRepository,
	screeningRepo repository.ScreeningRepository,
	vaccineRepo repository.VaccineRepository,
	vaccinationRepo repository.VaccinationRepository,
) *RegistrationQueryService {
	return &RegistrationQueryService{
		patientRepo:     patientRepo,
		screeningRepo:   screeningRepo,
		vaccineRepo:     vaccineRepo,
		vaccinationRepo: vaccinationRepo,
	}
}

func (s *RegistrationQueryService) Search(ctx context.Context, query string, page, limit int) (*dto.RegistrationListResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit <= 0 {
		limit = DefaultPageSize
	}
	if limit > MaxPageSize {
		limit = MaxPageSize
	}

	patients, total, err := s.patientRepo.Search(ctx, query, limit, (page-1)*limit)
	if err != nil {
		return nil, err
	}

	items := make([]dto.RegistrationSummary, 0, len(patients))
	for _, p := range patients {
		summary := dto.RegistrationSummary{
			PatientID:    p.PatientID,
			Prefix:       string(p.Prefix),
			FirstName:    p.FirstName,
			LastName:     p.LastName,
			DocumentType: string(p.DocumentType),
			IDCard:       p.IDCard,
			PassportID:   p.PassportID,
			TelNo:        p.TelNo,
			PatientType:  string(p.PatientType),
		}

		if vaccination, err := s.vaccinationRepo.FindLatestByPatientID(ctx, p.PatientID); err == nil && vaccination != nil {
			shotDate := vaccination.ShotDate.Format("2006-01-02")
			summary.ShotDate = &shotDate
		}

		items = append(items, summary)
	}

	return &dto.RegistrationListResponse{
		Total: total,
		Page:  page,
		Limit: limit,
		Items: items,
	}, nil
}

// GetDetail returns the full submitted form for one patient, or (nil, nil)
// if the patient does not exist.
func (s *RegistrationQueryService) GetDetail(ctx context.Context, patientID uint) (*dto.RegistrationDetail, error) {
	patient, err := s.patientRepo.FindByID(ctx, patientID)
	if err != nil {
		return nil, err
	}
	if patient == nil {
		return nil, nil
	}

	detail := &dto.RegistrationDetail{
		PatientID:         patient.PatientID,
		Prefix:            string(patient.Prefix),
		FirstName:         patient.FirstName,
		LastName:          patient.LastName,
		Sex:               string(patient.Sex),
		PatientType:       string(patient.PatientType),
		DocumentType:      string(patient.DocumentType),
		IDCard:            patient.IDCard,
		PassportID:        patient.PassportID,
		Age:               patient.Age,
		TelNo:             patient.TelNo,
		UnderlyingDisease: patient.UnderlyingDisease,
		Address:           patient.Address,
		ZipCode:           patient.ZipCode,
	}

	if record, err := s.screeningRepo.FindLatestRecordByPatientID(ctx, patientID); err == nil && record != nil {
		answers, err := s.screeningRepo.FindAnswersByRecordID(ctx, record.RecordID)
		if err == nil && len(answers) > 0 {
			ids := make([]uint, 0, len(answers))
			for _, a := range answers {
				ids = append(ids, a.QuestionID)
			}
			questions, err := s.screeningRepo.FindQuestionsByIDs(ctx, ids)
			questionText := make(map[uint]string, len(questions))
			if err == nil {
				for _, q := range questions {
					questionText[q.QuestionID] = q.QuestionText
				}
			}

			detail.Answers = make([]dto.ScreeningAnswerDetail, 0, len(answers))
			for _, a := range answers {
				detail.Answers = append(detail.Answers, dto.ScreeningAnswerDetail{
					QuestionID:   a.QuestionID,
					QuestionText: questionText[a.QuestionID],
					Answer:       a.Answer,
					Remark:       a.Remark,
				})
			}
		}
	}

	if vaccination, err := s.vaccinationRepo.FindLatestByPatientID(ctx, patientID); err == nil && vaccination != nil {
		shotDate := vaccination.ShotDate.Format("2006-01-02")
		detail.ShotDate = &shotDate

		if lot, err := s.vaccineRepo.FindLotByID(ctx, vaccination.LotID); err == nil && lot != nil {
			detail.LotNumber = &lot.LotNumber
			if vaccine, err := s.vaccineRepo.FindVaccineByID(ctx, lot.VaccineID); err == nil && vaccine != nil {
				detail.VaccineName = &vaccine.VaccineName
			}
		}
	}

	return detail, nil
}
