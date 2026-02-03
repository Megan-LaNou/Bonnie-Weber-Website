package handler

import (
	"bonnie-weber-website/pkg/meta"
	"bonnie-weber-website/templates/pages"

	"github.com/labstack/echo/v4"
)

func (h *Handler) Home(c echo.Context) error {
	m := meta.NewPageMeta(
		"Bar BK Leatherworks | Custom Patches, Leathers & Laser Engraving",
		"Bar BK Leatherworks - Custom embroidered patches, biker leathers, horse equipment, and laser engraving in Thorp, WI",
	)
	m.Keywords = "custom patches, embroidered patches, biker leathers, horse equipment, laser engraving, Thorp WI"

	return pages.Home(m).Render(c.Request().Context(), c.Response().Writer)
}
