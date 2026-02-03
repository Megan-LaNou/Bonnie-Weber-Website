package ctxkeys

type contextKey string

const (
	SiteNameKey      contextKey = "site_name"
	SiteURLKey       contextKey = "site_url"
	DefaultOGImageKey contextKey = "default_og_image"
)
