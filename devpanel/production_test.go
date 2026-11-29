package devpanel

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func panelStatus(t *testing.T, cfg Config, auth string) int {
	t.Helper()
	p := New(cfg)
	app := fiber.New()
	app.Use(p.RequestMiddleware())
	app.Use(p.GlobalGuard())
	p.Mount(app)
	req := httptest.NewRequest("GET", "/keel/panel/requests", nil)
	if auth != "" {
		req.Header.Set("Authorization", "Bearer "+auth)
	}
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode
}

func TestNew_ProductionWithoutSecretIsDisabled(t *testing.T) {
	if got := panelStatus(t, Config{Enabled: true, AppEnv: "production", Path: "/keel/panel"}, ""); got != 404 {
		t.Fatalf("panel reachable in production without a secret: %d", got)
	}
}

func TestNew_ProductionWithSecretStaysProtected(t *testing.T) {
	cfg := Config{Enabled: true, AppEnv: "production", Secret: "s3cret", Path: "/keel/panel"}
	if got := panelStatus(t, cfg, ""); got != 401 {
		t.Fatalf("no token: %d, want 401", got)
	}
	if got := panelStatus(t, cfg, "s3cret"); got != 200 {
		t.Fatalf("with token: %d, want 200", got)
	}
}

func TestNew_DevelopmentWithoutSecretIsOpen(t *testing.T) {
	if got := panelStatus(t, Config{Enabled: true, AppEnv: "development", Path: "/keel/panel"}, ""); got != 200 {
		t.Fatalf("development: %d, want 200", got)
	}
}

func TestRequestMiddleware_DisabledCapturesNothing(t *testing.T) {
	p := New(Config{Enabled: false, Path: "/keel/panel"})
	app := fiber.New()
	app.Use(p.RequestMiddleware())
	app.Get("/x", func(c *fiber.Ctx) error { return c.SendStatus(200) })
	if _, err := app.Test(httptest.NewRequest("GET", "/x", nil)); err != nil {
		t.Fatal(err)
	}
	if n := len(p.requests.snapshot()); n != 0 {
		t.Fatalf("disabled panel captured %d requests", n)
	}
}
