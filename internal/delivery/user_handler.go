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
// @Summary Create new user
// @Description Register a new user
// @Tags users
// @Accept json
// @Produce json
// @Param user body entity.User true "User info"
// @Success 200 {object} delivery.CreateUserResponse "user created"
// @Failure 400 {object} delivery.ErrorResponse "invalid request"
// @Router /users [post]
func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req entity.User

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(ErrorResponse{Message: "invalid body"})
	}

	id, err := h.usecase.Register(c.Context(), req)
	if err != nil {
		return c.Status(400).JSON(ErrorResponse{Message: err.Error()})
	}

	return c.JSON(CreateUserResponse{
		Message: "user created",
		UserID:  id,
	})
}
// GET /users/:id
// @Summary Get user by ID
// @Description Get a user by their ID
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} entity.User "user info"
// @Failure 400 {object} delivery.ErrorResponse "invalid request"
// @Failure 404 {object} delivery.ErrorResponse "user not found"
// @Router /users/{id} [get]
func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(ErrorResponse{Message: "invalid id"})
	}

	user, err := h.usecase.GetUser(c.Context(), id)
	if err != nil {
		return c.Status(500).JSON(ErrorResponse{Message: err.Error()})
	}
	if user == nil {
		return c.Status(404).JSON(ErrorResponse{Message: "user not found"})
	}

	return c.JSON(user)
}