package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"

	"github.com/shivam-js/ainyx-go-user-api/internal/handler"
	"github.com/shivam-js/ainyx-go-user-api/internal/repository"
	"github.com/shivam-js/ainyx-go-user-api/internal/service"
)

func SetupRoutes(app *fiber.App, db *pgx.Conn) {

	userRepo := repository.NewUserRepository(db)

	userService := service.NewUserService(userRepo)

	userHandler := handler.NewUserHandler(userService)

	app.Get("/", handler.HealthCheck)

	app.Post("/users", userHandler.CreateUser)

	app.Get("/users/:id", userHandler.GetUserByID)
}