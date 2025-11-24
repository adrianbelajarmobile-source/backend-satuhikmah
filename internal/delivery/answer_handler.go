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

func (h *AnswerHandler) Save(c *fiber.Ctx) error {

	var req entity.SaveAnswersRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "invalid body"})
	}

	if req.UserID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "user_id is required"})
	}

	if len(req.Answers) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "answers cannot be empty"})
	}

	answers := make([]entity.Answer, 0, len(req.Answers))

	for _, a := range req.Answers {
		if a.QuestionID == 0 {
			return c.Status(400).JSON(fiber.Map{"message": "question_id is required"})
		}

		if a.Score < 0 {
			return c.Status(400).JSON(fiber.Map{"message": "score cannot be negative"})
		}

		answers = append(answers, entity.Answer{
			UserID:     req.UserID,
			QuestionID: a.QuestionID,
			Score:      a.Score,
		})
	}

	if err := h.usecase.Save(c.Context(), answers); err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "failed to save answers"})
	}

	return c.JSON(SaveAnswersResponse{
		Message: "answers saved",
		Count:   len(answers),
	})
}
