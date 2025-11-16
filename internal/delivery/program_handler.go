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

// GET /programs?ids=1,2,3
func (h *ProgramHandler) GetPrograms(c *fiber.Ctx) error {
	idsStr := c.Query("ids")
	if idsStr == "" {
		return c.Status(400).JSON(fiber.Map{"message": "ids query param is required"})
	}

	idParts := strings.Split(idsStr, ",")
	var ids []int
	for _, s := range idParts {
		id, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"message": "invalid ids"})
		}
		ids = append(ids, id)
	}

	programs, err := h.usecase.GetProgramsByIDs(c.Context(), ids)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": err.Error()})
	}

	return c.JSON(programs)
}

// POST /programs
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
		return c.Status(500).JSON(fiber.Map{"message": err.Error()})
	}

	return c.JSON(fiber.Map{
		"message":    "program created successfully",
		"program_id": id,
	})
}
