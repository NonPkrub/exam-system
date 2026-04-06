package http

import (
	"exam-app/adapter/http/handler"
	_ "exam-app/docs"
	"exam-app/domain/port"

	swaggo "github.com/gofiber/contrib/v3/swaggo"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
)

func SetupRouter(app *fiber.App, svc port.QuestionService) {
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{"GET", "POST", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Content-Type"},
	}))

	app.Get("/", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"app":     "Exam API",
			"version": "1.0",
			"docs":    "/swagger/",
		})
	})

	app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
		})
	})

	app.Get("/docs", func(c fiber.Ctx) error {
		return c.Redirect().To("/swagger/")
	})
	app.Get("/swagger/*", swaggo.HandlerDefault)

	h := handler.NewQuestionHandler(svc)
	h.RegisterRoutes(app)
}
