package delivery

import (
	"satuhikmah-backend/internal/entity"
	"satuhikmah-backend/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type AnswerHandler struct {
	usecase usecase.AnswerUsecase
}

func NewAnswerHandler(u usecase.AnswerUsecase) *AnswerHandler {
	return &AnswerHandler{u}
}

type SaveAnswersResponse struct {
	Message string `json:"message"`
	Count   int    `json:"count"`
}

// POST /answers
// @Summary Save answers
// @Description Save user's answers
// @Tags answers
// @Accept json
// @Produce json
// @Param request body entity.SaveAnswersRequest true "Answers info"
// @Success 200 {object} delivery.SaveAnswersResponse "answers saved"
// @Failure 400 {object} delivery.ErrorResponse "invalid request"
// @Failure 500 {object} delivery.ErrorResponse "internal server error"
// @Router /answers [post]
func (h *AnswerHandler) Save(c *fiber.Ctx) error {

	var req entity.SaveAnswersRequest

	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}

	// convert input → []Answer
	answers := make([]entity.Answer, 0)

	for _, a := range req.Answers {
		answers = append(answers, entity.Answer{
			UserID:     req.UserID,
			QuestionID: a.QuestionID,
			Score:      a.Score,
		})
	}

	if err := h.usecase.Save(c.Context(), answers); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	resp := SaveAnswersResponse{
	Message: "answers saved",
	Count:   len(answers),
}

return c.JSON(resp)
}
