package routes

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"vaccinework-api/handler"
	"vaccinework-api/middleware"
	"vaccinework-api/repository/mysql"
	"vaccinework-api/service"
)

func RegisterRoutes(server *gin.Engine, db *gorm.DB) {
	server.Use(middleware.RequestID())
	server.Use(middleware.Logger())
	server.Use(middleware.Recovery())
	server.Use(middleware.CORS())

	server.GET("/health", handler.HealthCheck(db))

	patientRepo := mysql.NewMySQLPatientRepository(db)
	screeningRepo := mysql.NewMySQLScreeningRepository(db)
	vaccineRepo := mysql.NewMySQLVaccineRepository(db)
	vaccinationRepo := mysql.NewMySQLVaccinationRepository(db)

	registerService := service.NewRegisterService(db, patientRepo, screeningRepo, vaccineRepo, vaccinationRepo)
	registrationQueryService := service.NewRegistrationQueryService(patientRepo, screeningRepo, vaccineRepo, vaccinationRepo)
	lineRegisterService := service.NewLineRegisterService(patientRepo)
	vaccinationService := service.NewVaccinationService(db, patientRepo, vaccineRepo, vaccinationRepo)

	api := server.Group("/api/v1")
	{
		api.GET("/health", handler.HealthCheck(db))

		// ── Patient / Screening / Vaccination registration ──────────────────
		api.POST("/registrations", handler.RegisterPortal(registerService))
		api.GET("/registrations", handler.SearchRegistrations(registrationQueryService))
		api.GET("/registrations/:patient_id", handler.GetRegistrationDetail(registrationQueryService))
		api.GET("/screening-questions", handler.ListScreeningQuestions(screeningRepo))

		// ── LINE miniapp ─────────────────────────────────────────────────────
		api.POST("/line/register-vaccine", handler.LineRegisterVaccine(lineRegisterService))

		// ── Vaccine / Vaccine_Lot (admin) ────────────────────────────────────
		api.POST("/vaccines", handler.CreateVaccine(vaccineRepo))
		api.POST("/vaccines/:vaccine_id/lots", handler.CreateVaccineLot(vaccineRepo))

		// ── Vaccination Record ───────────────────────────────────────────────
		api.POST("/vaccination-records", handler.CreateVaccinationRecord(vaccinationService))
	}
}
