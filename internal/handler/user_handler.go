package handler

import (
	"errors"
	"strconv"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	"github.com/shivam-js/ainyx-go-user-api/internal/logger"
	"github.com/shivam-js/ainyx-go-user-api/internal/models"
	"github.com/shivam-js/ainyx-go-user-api/internal/service"
)

type UserHandler struct {
	service   *service.UserService
	validator *validator.Validate
}

func NewUserHandler(service *service.UserService) *UserHandler {
	return &UserHandler{
		service:   service,
		validator: validator.New(),
	}
}

func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req models.CreateUserRequest

	if err := c.BodyParser(&req); err != nil {
		logger.Log.Error(
			"failed to parse request body",
			zap.Error(err),
		)

		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if err := h.validator.Struct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": validationError(err),
		})
	}

	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid dob format",
		})
	}

	user := models.User{
		Name: req.Name,
		DOB:  dob,
	}

	createdUser, err := h.service.CreateUser(
		c.Context(),
		user,
	)

	if err != nil {
		logger.Log.Error(
			"failed to create user",
			zap.Error(err),
		)

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(createdUser)
}

func (h *UserHandler) GetUserByID(c *fiber.Ctx) error {
	idParam := c.Params("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		logger.Log.Warn(
			"invalid user id",
			zap.String("id", idParam),
		)

		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid user id",
		})
	}

	user, err := h.service.GetUserByID(
		c.Context(),
		id,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "user not found",
			})
		}

		logger.Log.Error(
			"failed to get user",
			zap.Error(err),
			zap.Int("user_id", id),
		)

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	return c.JSON(user)
}

func HealthCheck(c *fiber.Ctx) error {
	return c.SendString("API is running...")
}

func validationError(err error) string {
	if validationErrors, ok := err.(validator.ValidationErrors); ok {

		for _, fieldError := range validationErrors {

			switch fieldError.Field() {

			case "Name":
				switch fieldError.Tag() {
				case "required":
					return "name is required"
				case "min":
					return "name must be at least 2 characters"
				}

			case "DOB":
				if fieldError.Tag() == "required" {
					return "dob is required"
				}
			}
		}
	}

	return "validation failed"
}