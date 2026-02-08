package api

import (
	"os"

	"github.com/gofiber/fiber/v2"
)

func StartServer() {
	app := fiber.New()

	// Button to insert API key for Gemini developer tools
	app.Post("/api/config/gemini", func(c *fiber.Ctx) error {
		req := struct {
			Key string `json:"api_key"`
		}{}
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).SendString("Invalid data")
		}

		os.Setenv("GEMINI_API_KEY", req.Key)
		return c.JSON(fiber.Map{"status": "Key Updated"})
	})

	app.Listen(":3000")
}
