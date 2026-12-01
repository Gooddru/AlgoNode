package api

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
)

const maxRequestBodySize = 1 << 20

func New(db *sql.DB, pythonURL string, indexHTML []byte) *fiber.App {
	app := fiber.New(fiber.Config{BodyLimit: maxRequestBodySize})
	client := &http.Client{Timeout: 10 * time.Second}

	app.Get("/", func(c *fiber.Ctx) error {
		c.Type("html", "utf-8")
		return c.Send(indexHTML)
	})
	registerSavedGraphRoutes(app, db)

	app.Get("/health", func(c *fiber.Ctx) error {
		if err := db.PingContext(c.UserContext()); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"status": "unavailable",
				"error":  "База данных недоступна",
			})
		}
		return c.JSON(fiber.Map{"status": "ok"})
	})
	registerAnalysisRoutes(app, db, client, pythonURL)
	return app
}
