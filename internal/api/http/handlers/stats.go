package handlers

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"

	"github.com/arashzjahangiri/URLShortener/internal/urls"
)

func NewStats(r fiber.Router, logger *zap.Logger, urls urls.Service) {
	handler := &stats{logger: logger, urls: urls}
	r.Get("/:id/stats", handler.getStats)
}

type stats struct {
	logger *zap.Logger
	urls   urls.Service
}

func (s *stats) getStats(c fiber.Ctx) error {
	id := c.Params("id")
	if len(id) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "id is required"})
	}

	result, err := s.urls.Stats(c.Context(), id)
	if err != nil {
		if errors.Is(err, urls.ErrStatsIDNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "id not found"})
		}
		s.logger.Error("error retrieving stats", zap.String("id", id), zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": "internal error"})
	}

	return c.Status(fiber.StatusOK).JSON(result)
}
