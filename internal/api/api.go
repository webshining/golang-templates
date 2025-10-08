package api

import (
	"bot/internal/config"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type api struct {
	router fiber.Router
	config config.ServerConfig
}

func New(app *fiber.App, config config.ServerConfig, logger *zap.Logger) *api {
	return &api{router: app.Group("/api"), config: config}
}

type routerInterface interface {
	Router(router fiber.Router)
}

func (s *api) RegisterRouter(routers ...routerInterface) {
	for _, router := range routers {
		router.Router(s.router)
	}
}
