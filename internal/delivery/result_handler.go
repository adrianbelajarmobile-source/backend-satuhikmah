package delivery

import (
	"satuhikmah-backend/internal/entity"
	"satuhikmah-backend/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type ResultHandler struct {
	resultUsecase         usecase.ResultUsecase
	userUsecase           usecase.UserUsecase
	practicalStepsUsecase usecase.PracticalStepsUsecase
}

func NewResultHandler(
	r usecase.ResultUsecase,
	u usecase.UserUsecase,
	ps usecase.PracticalStepsUsecase,
) *ResultHandler {
	return &ResultHandler{
		resultUsecase:         r,
		userUsecase:           u,
		practicalStepsUsecase: ps,
	}
}

func (h *ResultHandler) CalculateResult(c *fiber.Ctx) error {
	var req struct {
		Name        string          `json:"name"`
		Email       string          `json:"email"`
		PhoneNumber string          `json:"phone_number"`
		Gender      entity.Gender   `json:"gender"`
		Answers     []entity.Answer `json:"answers"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "invalid body"})
	}

	if req.Email == "" {
		return c.Status(400).JSON(fiber.Map{"message": "email is required"})
	}

	if len(req.Answers) == 0 {
		return c.Status(400).JSON(fiber.Map{"message": "answers cannot be empty"})
	}

	user, err := h.userUsecase.GetByEmail(c.Context(), req.Email)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "failed to fetch user"})
	}

	var userID int

	if user == nil {
		id, err := h.userUsecase.Register(c.Context(), entity.User{
			Name:        req.Name,
			Email:       req.Email,
			PhoneNumber: req.PhoneNumber,
			Gender:      req.Gender,
		})
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"message": "failed to create user"})
		}
		userID = id
	} else {
		userID = user.ID
	}

	for i := range req.Answers {
		req.Answers[i].UserID = userID
	}

	result, err := h.resultUsecase.CalculateAndSave(c.Context(), userID, req.Answers)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "failed to calculate result"})
	}

	return c.JSON(fiber.Map{
		"user": fiber.Map{
			"id":           userID,
			"name":         req.Name,
			"email":        req.Email,
			"phone_number": req.PhoneNumber,
			"gender":       req.Gender,
		},
		"result": result,
	})
}

func (h *ResultHandler) GetByUserResult(c *fiber.Ctx) error {
	userID := c.Params("user_id")

	weaknesses, err := h.resultUsecase.GetWeaknessesByUserID(c.Context(), userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"message": "failed to fetch result",
		})
	}

	steps, err := h.practicalStepsUsecase.GetStepsByWeaknesses(c.Context(), weaknesses)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"message": "failed to fetch practical steps",
		})
	}

	return c.JSON(fiber.Map{
		"user_id":         userID,
		"weaknesses":      weaknesses,
		"practical_steps": steps,
	})
}
