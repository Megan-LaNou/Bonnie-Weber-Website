package meta

import (
	"context"

	"bonnie-weber-website/pkg/ctxkeys"
)

func SiteNameFromCtx(ctx context.Context) string {
	if v, ok := ctx.Value(ctxkeys.SiteNameKey).(string); ok {
		return v
	}
	return "Bar BK Leatherworks"
}

func SiteURLFromCtx(ctx context.Context) string {
	if v, ok := ctx.Value(ctxkeys.SiteURLKey).(string); ok {
		return v
	}
	return "http://localhost:3000"
}

func DefaultOGImageFromCtx(ctx context.Context) string {
	if v, ok := ctx.Value(ctxkeys.DefaultOGImageKey).(string); ok {
		return v
	}
	return "/static/images/og-default.png"
}
