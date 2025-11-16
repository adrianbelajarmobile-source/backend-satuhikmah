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

// POST /result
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

	user, _ := h.userUsecase.GetByEmail(c.Context(), req.Email)
	userID := 0
	if user == nil {
		id, _ := h.userUsecase.Register(c.Context(), entity.User{
			Name:        req.Name,
			Email:       req.Email,
			PhoneNumber: req.PhoneNumber,
			Gender:      req.Gender,
		})
		userID = id
	} else {
		userID = user.ID
	}

	for i := range req.Answers {
		req.Answers[i].UserID = userID
	}

	result, err := h.resultUsecase.CalculateAndSave(c.Context(), userID, req.Answers)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": err.Error()})
	}

	// Kosongkan practical steps sebelum dikirim ke client
	// result.PracticalSteps = nil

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
