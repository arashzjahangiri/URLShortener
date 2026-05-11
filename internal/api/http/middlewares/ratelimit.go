package middlewares

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"go.uber.org/zap"
)

type RateLimitConfig struct {
	// Max requests per window per IP.
	Max int
	// Window duration.
	Window time.Duration
}

func NewRateLimit(router fiber.Router, logger *zap.Logger, cfg RateLimitConfig) {
	router.Use(limiter.New(limiter.Config{
		Max:        cfg.Max,
		Expiration: cfg.Window,
		KeyGenerator: func(c fiber.Ctx) string {
			return c.IP()
		},
		LimitReached: func(c fiber.Ctx) error {
			logger.Warn("rate limit reached", zap.String("ip", c.IP()))
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"message": "too many requests, please slow down",
			})
		},
	}))
}
