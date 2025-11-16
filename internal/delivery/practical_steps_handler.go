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

// GET /practical_steps?cores=Attachment,Identity
func (h *PracticalStepsHandler) GetByCores(c *fiber.Ctx) error {
	cores := c.Query("cores")
	if cores == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "cores query required"})
	}

	coreList := strings.Split(cores, ",")
	steps, err := h.psUsecase.GetStepsByWeaknesses(c.Context(), coreList)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}

	return c.JSON(fiber.Map{"practical_steps": steps})
}

// GET /result/:user_id/practical_steps
func (h *PracticalStepsHandler) GetByUserResult(c *fiber.Ctx) error {
	userID := c.Params("user_id")
	if userID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "user_id required"})
	}

	cores, err := h.psUsecase.GetCoresByUserResult(c.Context(), userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}

	steps, err := h.psUsecase.GetStepsByWeaknesses(c.Context(), cores)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}

	return c.JSON(fiber.Map{"practical_steps": steps})
}
