package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/ravenpair/ravenpair/pkg/uid"
)

func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := c.Get("X-Request-ID")
		if id == "" {
			id = uid.New()
		}
		c.Locals("request_id", id)
		c.Set("X-Request-ID", id)
		return c.Next()
	}
}
