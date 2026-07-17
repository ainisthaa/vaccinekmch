package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"vaccinework-api/domain"
	"vaccinework-api/dto"
	"vaccinework-api/repository"
)

// CreateVaccine handles POST /api/v1/vaccines — admin-facing, adds a new
// vaccine to the catalog.
func CreateVaccine(vaccineRepo repository.VaccineRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.CreateVaccineRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
			return
		}

		v := &domain.Vaccine{VaccineName: req.VaccineName, CreatedBy: "admin"}
		if err := vaccineRepo.CreateVaccine(c.Request.Context(), v); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
			return
		}

		c.JSON(http.StatusCreated, dto.CreateVaccineResponse{VaccineID: v.VaccineID})
	}
}

// CreateVaccineLot handles POST /api/v1/vaccines/:vaccine_id/lots —
// admin-facing, adds a new lot of stock under an existing vaccine.
func CreateVaccineLot(vaccineRepo repository.VaccineRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		vaccineID, err := strconv.ParseUint(c.Param("vaccine_id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "invalid vaccine_id"})
			return
		}

		var req dto.CreateVaccineLotRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
			return
		}

		vaccine, err := vaccineRepo.FindVaccineByID(c.Request.Context(), uint(vaccineID))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
			return
		}
		if vaccine == nil {
			c.JSON(http.StatusNotFound, gin.H{"message": "vaccine not found"})
			return
		}

		lot := &domain.VaccineLot{
			VaccineID:         uint(vaccineID),
			LotNumber:         req.LotNumber,
			InitialQuantity:   req.InitialQuantity,
			RemainingQuantity: req.InitialQuantity,
			CreatedBy:         "admin",
		}
		if err := vaccineRepo.CreateLot(c.Request.Context(), lot); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
			return
		}

		c.JSON(http.StatusCreated, dto.CreateVaccineLotResponse{LotID: lot.LotID})
	}
}
