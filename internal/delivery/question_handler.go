package delivery

import (
	"satuhikmah-backend/internal/entity"
	"satuhikmah-backend/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type QuestionHandler struct {
	usecase usecase.QuestionUsecase
}

func NewQuestionHandler(u usecase.QuestionUsecase) *QuestionHandler {
	return &QuestionHandler{u}
}

// ==========================
// Struct untuk Swagger/API
// ==========================
type GetAllQuestionsResponse struct {
	Cores     []entity.Core     `json:"cores"`    
	Questions []entity.Question `json:"questions"`
}

type ErrorResponse struct {
	Message string `json:"message"`
}

// ==========================
// Handler
// ==========================

// GET /questions
// @Summary Get all questions
// @Description Get all questions and their cores
// @Tags questions
// @Accept json
// @Produce json
// @Success 200 {object} delivery.GetAllQuestionsResponse "list of questions with cores"
// @Failure 400 {object} delivery.ErrorResponse "invalid request"
// @Failure 500 {object} delivery.ErrorResponse "internal server error"
// @Router /questions [get]
func (h *QuestionHandler) GetAll(c *fiber.Ctx) error {

	questions, core, err := h.usecase.GetAll(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{
			Message: err.Error(),
		})
	}

	resp := GetAllQuestionsResponse{
		Cores:     core,
		Questions: questions,
	}

	return c.JSON(resp)
}
