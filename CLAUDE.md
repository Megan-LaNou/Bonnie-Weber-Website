# Bar BK Leatherworks - AI Assistant Guide

## Critical Build Error Section

**ALWAYS check `./tmp/air-combined.log` after making code changes**

- This log contains compilation errors, template generation errors
- Never assume code changes succeeded without checking this log

## Development Workflow

**`make dev` is always running during development**

It automatically:
- Kills existing process
- Regenerates Templ templates
- Runs go mod tidy
- Rebuilds and restarts

**Developer does NOT need to manually run:**
- `templ generate`
- `go build`
- `air`

## Environment Configuration

All config via `.envrc` with direnv:

- `PORT` - Server port (default: 3000)
- `ENV` - Environment (development/production)
- `LOG_LEVEL` - DEBUG/INFO/WARN/ERROR
- `SITE_NAME` - Website name
- `SITE_URL` - Full site URL
- `DEFAULT_OG_IMAGE` - Default Open Graph image

## Key Commands

| Command | Description |
|---------|-------------|
| `make dev` | Start with hot reload (main workflow) |
| `make build` | Build production binary |
| `make test` | Run tests with race detection |
| `make lint` | Run linters |
| `make generate` | Generate templ code |
| `make css-watch` | Watch Tailwind (run in separate terminal) |

## Project Structure

| Directory | Purpose |
|-----------|---------|
| `cmd/server/` | Entry point and code generation |
| `internal/config/` | Environment configuration |
| `internal/handler/` | HTTP handlers |
| `internal/middleware/` | Echo middleware |
| `internal/meta/` | SEO metadata management |
| `templates/` | Templ templates |
| `static/` | CSS, JS, images |

## Code Patterns

**Logging:**
- Use `slog` (never `fmt.Printf` or `log.Printf`)
- Include context: `slog.InfoContext(ctx, "message", "key", value)`

**Errors:**
- Wrap with context using `fmt.Errorf("context: %w", err)`

**Templates:**
- Use Templ components for type safety
- All templates are in `templates/` directory
- Meta tags are passed from handlers

**Static Files:**
- Served from `/static` route
- CSS is in `static/css/output.css` (generated from input.css)
- JS is in `static/js/main.js`

## Converting from HTML

This project was converted from a static HTML website to Go + Templ. The original files are preserved:
- Original content is maintained in Templ templates
- All styling is preserved in `static/css/main.css`
- All JavaScript functionality is in `static/js/main.js`

## Meta Tags & SEO

Each page defines its own meta:
```go
m := meta.NewPageMeta(
    "Page Title",
    "Page description for SEO",
)
m.Keywords = "keyword1, keyword2"
m.OGImage = "/static/images/custom-og.jpg" // optional
```

Meta is passed to templates and rendered in the layout.

## Common Tasks

### Adding a New Page
1. Create handler in `internal/handler/`
2. Create template in `templates/pages/`
3. Register route in `handler.RegisterRoutes()`
4. Define page meta in handler

### Updating Styles
- Edit `static/css/main.css`
- Or add Tailwind classes directly to templates
- Run `make css` to rebuild

### Testing
- `make test` - Run all tests
- `make lint` - Check code quality

## Development Tips

1. Keep `make dev` running in one terminal
2. Optionally run `make css-watch` in another terminal for live CSS updates
3. Check `./tmp/air-combined.log` if something breaks
4. The server auto-restarts on file changes

## Project Status

✅ Converted from static HTML to Go + Templ
✅ All original functionality preserved
✅ SEO and meta tags properly configured
✅ Hot reload development environment
⚠️ No database (static site)
⚠️ Form submission needs backend integration (currently client-side only)
