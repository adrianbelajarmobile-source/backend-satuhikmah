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

type GetAllQuestionsResponse struct {
	Cores     []entity.Core     `json:"cores"`
	Questions []entity.Question `json:"questions"`
}

type ErrorResponse struct {
	Message string `json:"message"`
}

func (h *QuestionHandler) GetAll(c *fiber.Ctx) error {
	questions, cores, err := h.usecase.GetAll(c.Context())
	if err != nil {
		return c.Status(500).JSON(ErrorResponse{Message: "failed to fetch questions"})
	}

	return c.JSON(GetAllQuestionsResponse{
		Cores:     cores,
		Questions: questions,
	})
}