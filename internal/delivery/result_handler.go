package delivery

import (
	"satuhikmah-backend/internal/entity"
	"satuhikmah-backend/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type ResultHandler struct {
	usecase     usecase.ResultUsecase
	userUsecase usecase.UserUsecase
}

func NewResultHandler(r usecase.ResultUsecase, u usecase.UserUsecase) *ResultHandler {
	return &ResultHandler{
		usecase:     r,
		userUsecase: u,
	}
}

type CalculateResultResponse struct {
	User struct {
		ID          int           `json:"id"`
		Name        string        `json:"name"`
		Email       string        `json:"email"`
		PhoneNumber string        `json:"phone_number"`
		Gender      entity.Gender `json:"gender"`
	} `json:"user"`
	Result entity.Result `json:"result"`
}

// POST /result
// POST /result
// @Summary Calculate result
// @Description Register a new user
// @Tags users
// @Accept json
// @Produce json
// @Param user body entity.User true "User info"
// @Success 200 {object} delivery.CalculateResultResponse "user info with result"
// @Failure 400 {object} delivery.ErrorResponse "invalid request"
// @Failure 500 {object} delivery.ErrorResponse "internal server error"
// @Router /result [post]
func (h *ResultHandler) CalculateResult(c *fiber.Ctx) error {
	var req struct {
		Name        string          `json:"name"`
		Email       string          `json:"email"`
		PhoneNumber string          `json:"phone_number"`
		Gender      entity.Gender   `json:"gender"`
		Answers     []entity.Answer `json:"answers"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(ErrorResponse{Message: "invalid body"})
	}

	user, _ := h.userUsecase.GetByEmail(c.Context(), req.Email)
	var userID int
	if user == nil {
		newUser := entity.User{
			Name:        req.Name,
			Email:       req.Email,
			PhoneNumber: req.PhoneNumber,
			Gender:      req.Gender,
		}
		id, err := h.userUsecase.Register(c.Context(), newUser)
		if err != nil {
			return c.Status(500).JSON(ErrorResponse{Message: err.Error()})
		}
		userID = id
	} else {
		userID = user.ID
	}

	for i := range req.Answers {
		req.Answers[i].UserID = userID
	}

	result, err := h.usecase.CalculateAndSave(c.Context(), userID, req.Answers)
	if err != nil {
		return c.Status(500).JSON(ErrorResponse{Message: err.Error()})
	}

	resp := CalculateResultResponse{}
	resp.User.ID = userID
	resp.User.Name = req.Name
	resp.User.Email = req.Email
	resp.User.PhoneNumber = req.PhoneNumber
	resp.User.Gender = req.Gender
	resp.Result = result

	return c.JSON(resp)
}
