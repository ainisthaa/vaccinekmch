package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"vaccinework-api/dto"
	"vaccinework-api/repository"
	"vaccinework-api/service"
)

// CreateVaccinationRecord handles POST /api/v1/vaccination-records —
// records that a specific patient received a dose from a specific lot.
func CreateVaccinationRecord(svc *service.VaccinationService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.CreateVaccinationRecordRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
			return
		}

		resp, err := svc.CreateRecord(c.Request.Context(), req)
		if err != nil {
			switch {
			case errors.Is(err, service.ErrPatientNotFound):
				c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
			case errors.Is(err, repository.ErrNoStock):
				c.JSON(http.StatusConflict, gin.H{"message": "no vaccine stock available in that lot"})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
			}
			return
		}

		c.JSON(http.StatusCreated, resp)
	}
}
