package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"vaccinework-api/dto"
	"vaccinework-api/repository"
)

func ListScreeningQuestions(repo repository.ScreeningRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		questions, err := repo.ListActiveQuestions(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
			return
		}

		resp := make([]dto.ScreeningQuestionResponse, 0, len(questions))
		for _, q := range questions {
			resp = append(resp, dto.ScreeningQuestionResponse{
				QuestionID:   q.QuestionID,
				QuestionText: q.QuestionText,
				DisplayOrder: q.DisplayOrder,
			})
		}

		c.JSON(http.StatusOK, resp)
	}
}
