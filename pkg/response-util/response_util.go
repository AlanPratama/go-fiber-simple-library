package responseutil

import (
	"github.com/gofiber/fiber/v2"
)

func BuildResponse(ctx *fiber.Ctx, statusCode int, message string, data interface{}) error {
	return ctx.Status(statusCode).JSON(fiber.Map{
		"message": message,
		"data":    data,
	})
}
