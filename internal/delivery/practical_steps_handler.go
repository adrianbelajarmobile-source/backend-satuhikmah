package delivery

import (
	"satuhikmah-backend/internal/usecase"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type PracticalStepsHandler struct {
	psUsecase usecase.PracticalStepsUsecase
}

func NewPracticalStepsHandler(ps usecase.PracticalStepsUsecase) *PracticalStepsHandler {
	return &PracticalStepsHandler{psUsecase: ps}
}

func (h *PracticalStepsHandler) GetByCores(c *fiber.Ctx) error {
	cores := c.Query("cores")
	if cores == "" {
		return c.Status(400).JSON(fiber.Map{"message": "cores query required"})
	}

	coreList := strings.Split(cores, ",")
	clean := make([]string, 0)

	for _, v := range coreList {
		v = strings.TrimSpace(v)
		if v != "" {
			clean = append(clean, v)
		}
	}

	if len(clean) == 0 {
		return c.Status(400).JSON(fiber.Map{"message": "invalid cores"})
	}

	steps, err := h.psUsecase.GetStepsByWeaknesses(c.Context(), clean)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "failed to get steps"})
	}

	return c.JSON(fiber.Map{"practical_steps": steps})
}

func (h *PracticalStepsHandler) GetByUserResult(c *fiber.Ctx) error {
	userID := c.Params("user_id")
	if userID == "" {
		return c.Status(400).JSON(fiber.Map{"message": "user_id required"})
	}

	cores, err := h.psUsecase.GetCoresByUserResult(c.Context(), userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "failed to get user cores",  "error":   err.Error(),})
	}

	steps, err := h.psUsecase.GetStepsByWeaknesses(c.Context(), cores)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "failed to get steps"})
	}

	return c.JSON(fiber.Map{"practical_steps": steps})
}