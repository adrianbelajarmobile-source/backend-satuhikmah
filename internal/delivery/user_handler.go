package delivery

import (
	"satuhikmah-backend/internal/entity"
	"satuhikmah-backend/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type UserHandler struct {
	usecase usecase.UserUsecase
}

func NewUserHandler(u usecase.UserUsecase) *UserHandler {
	return &UserHandler{u}
}

type CreateUserResponse struct {
	Message string `json:"message"`
	UserID  int    `json:"user_id"`
}

func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req entity.User

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "invalid body"})
	}

	if req.Email == "" {
		return c.Status(400).JSON(fiber.Map{"message": "email is required"})
	}

	id, err := h.usecase.Register(c.Context(), req)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "failed to create user"})
	}

	return c.JSON(CreateUserResponse{
		Message: "user created",
		UserID:  id,
	})
}

func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return c.Status(400).JSON(fiber.Map{"message": "invalid id"})
	}

	user, err := h.usecase.GetUser(c.Context(), id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "failed to fetch user"})
	}
	if user == nil {
		return c.Status(404).JSON(fiber.Map{"message": "user not found"})
	}

	return c.JSON(user)
}