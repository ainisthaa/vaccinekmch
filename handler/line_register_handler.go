package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"vaccinework-api/dto"
	"vaccinework-api/service"
)

// LineRegisterVaccine handles POST /api/v1/line/register-vaccine, the LINE
// miniapp's register-vaccine page. It reports whether the id_card matches a
// Patient already registered via the web portal, so the miniapp can route
// to register-success (found) or check-vaccine (not found).
func LineRegisterVaccine(svc *service.LineRegisterService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.LineRegisterVaccineRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
			return
		}

		resp, err := svc.RegisterVaccine(c.Request.Context(), req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}
