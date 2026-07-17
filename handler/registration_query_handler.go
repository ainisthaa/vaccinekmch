package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"vaccinework-api/service"
)

// SearchRegistrations handles GET /api/v1/registrations?q=&page=&limit=
// The search matches id_card, passport_id, first_name, last_name, or tel_no.
func SearchRegistrations(svc *service.RegistrationQueryService) gin.HandlerFunc {
	return func(c *gin.Context) {
		query := c.Query("q")
		page, _ := strconv.Atoi(c.Query("page"))
		limit, _ := strconv.Atoi(c.Query("limit"))

		resp, err := svc.Search(c.Request.Context(), query, page, limit)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}

// GetRegistrationDetail handles GET /api/v1/registrations/:patient_id
func GetRegistrationDetail(svc *service.RegistrationQueryService) gin.HandlerFunc {
	return func(c *gin.Context) {
		patientID, err := strconv.ParseUint(c.Param("patient_id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "invalid patient_id"})
			return
		}

		detail, err := svc.GetDetail(c.Request.Context(), uint(patientID))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
			return
		}
		if detail == nil {
			c.JSON(http.StatusNotFound, gin.H{"message": "patient not found"})
			return
		}

		c.JSON(http.StatusOK, detail)
	}
}
