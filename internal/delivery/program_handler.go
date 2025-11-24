package delivery

import (
	"satuhikmah-backend/internal/entity"
	"satuhikmah-backend/internal/usecase"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type ProgramHandler struct {
	usecase usecase.ProgramUsecase
}

func NewProgramHandler(u usecase.ProgramUsecase) *ProgramHandler {
	return &ProgramHandler{usecase: u}
}

func (h *ProgramHandler) GetPrograms(c *fiber.Ctx) error {
	idsStr := c.Query("ids")
	if idsStr == "" {
		return c.Status(400).JSON(fiber.Map{"message": "ids query param is required"})
	}

	parts := strings.Split(idsStr, ",")
	ids := make([]int, 0, len(parts))

	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		id, err := strconv.Atoi(p)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"message": "invalid ids"})
		}
		ids = append(ids, id)
	}

	if len(ids) == 0 {
		return c.Status(400).JSON(fiber.Map{"message": "no valid ids"})
	}

	programs, err := h.usecase.GetProgramsByIDs(c.Context(), ids)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "failed to fetch programs"})
	}

	return c.JSON(programs)
}

func (h *ProgramHandler) CreateProgram(c *fiber.Ctx) error {
	var dto entity.CreateProgramDTO

	if err := c.BodyParser(&dto); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "invalid request body"})
	}

	if dto.Name == "" || dto.Description == "" || dto.PhoneNumber == "" {
		return c.Status(400).JSON(fiber.Map{"message": "all fields are required"})
	}

	if len(dto.CoreIDs) == 0 {
		return c.Status(400).JSON(fiber.Map{"message": "core_ids is required"})
	}

	id, err := h.usecase.CreateProgram(c.Context(), dto)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "failed to create program"})
	}

	return c.JSON(fiber.Map{
		"message":    "program created successfully",
		"program_id": id,
	})
}