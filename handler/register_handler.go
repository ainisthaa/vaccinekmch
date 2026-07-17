package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"vaccinework-api/dto"
	"vaccinework-api/repository"
	"vaccinework-api/service"
)

func RegisterPortal(svc *service.RegisterService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.RegisterPortalRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
			return
		}

		resp, err := svc.RegisterPortal(c.Request.Context(), req)
		if err != nil {
			switch {
			case errors.Is(err, service.ErrInvalidDocument):
				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
			case errors.Is(err, repository.ErrNoStock):
				c.JSON(http.StatusConflict, gin.H{"message": "no vaccine stock available"})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
			}
			return
		}

		c.JSON(http.StatusCreated, resp)
	}
}
