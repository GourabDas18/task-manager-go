package main

import (
	"github.com/gofiber/fiber/v3"
	service "gourab.dev/task-manager/cmd/services"
)

func main() {

	service.NewDBService()

	defer service.Db.Close()

	app := fiber.New(fiber.Config{
		AppName: "Task Manager",
	})

	app.Get("/api/", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"success": true,
			"message": "hi, there from task manager",
		})
	})

	app.Listen(":7890")
}
