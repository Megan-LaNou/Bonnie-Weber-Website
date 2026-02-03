package middleware

import (
	"context"
	"log/slog"
	"time"

	"bonnie-weber-website/pkg/config"
	"bonnie-weber-website/pkg/ctxkeys"

	"github.com/labstack/echo/v4"
	echomiddleware "github.com/labstack/echo/v4/middleware"
)

func Setup(e *echo.Echo, cfg *config.Config) {
	e.Use(echomiddleware.RequestID())

	e.Use(echomiddleware.RequestLoggerWithConfig(echomiddleware.RequestLoggerConfig{
		LogStatus:   true,
		LogURI:      true,
		LogError:    true,
		LogLatency:  true,
		LogMethod:   true,
		HandleError: true,
		LogValuesFunc: func(c echo.Context, v echomiddleware.RequestLoggerValues) error {
			if v.Error == nil {
				slog.InfoContext(c.Request().Context(), "request",
					"method", v.Method,
					"uri", v.URI,
					"status", v.Status,
					"latency", v.Latency,
				)
			} else {
				slog.ErrorContext(c.Request().Context(), "request_error",
					"method", v.Method,
					"uri", v.URI,
					"status", v.Status,
					"latency", v.Latency,
					"error", v.Error,
				)
			}
			return nil
		},
	}))

	e.Use(echomiddleware.Recover())

	e.Use(echomiddleware.TimeoutWithConfig(echomiddleware.TimeoutConfig{
		Timeout: 30 * time.Second,
	}))

	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ctx := c.Request().Context()
			ctx = setConfigInContext(ctx, cfg)
			c.SetRequest(c.Request().WithContext(ctx))
			return next(c)
		}
	})
}

func setConfigInContext(ctx context.Context, cfg *config.Config) context.Context {
	ctx = context.WithValue(ctx, ctxkeys.SiteNameKey, cfg.Site.Name)
	ctx = context.WithValue(ctx, ctxkeys.SiteURLKey, cfg.Site.URL)
	ctx = context.WithValue(ctx, ctxkeys.DefaultOGImageKey, cfg.Site.DefaultOGImage)
	return ctx
}
