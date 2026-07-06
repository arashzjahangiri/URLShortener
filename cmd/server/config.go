package main

import (
	"urlshortener/internal/urls"
	"urlshortener/pkg/observability/logger"
)

type Config struct {
	URLs   *urls.Config   `required:"true"`
	Logger *logger.Config `required:"true"`
}
