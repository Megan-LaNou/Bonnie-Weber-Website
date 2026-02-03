package handler

import (
	"bonnie-weber-website/pkg/config"

	"github.com/labstack/echo/v4"
)

type Handler struct {
	cfg *config.Config
}

func New(cfg *config.Config) *Handler {
	return &Handler{
		cfg: cfg,
	}
}

func (h *Handler) RegisterRoutes(e *echo.Echo) {
	// Static files
	e.Static("/static", "static")

	// Pages
	e.GET("/", h.Home)
}
