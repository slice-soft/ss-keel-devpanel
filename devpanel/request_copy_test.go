package devpanel

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

// The request log is read after the requests ended. In Fiber's zero-copy mode
// it showed paths spliced from later requests ("/api/bootstraprsons-csvv").
func TestRequestMiddleware_EntriesSurviveBufferReuse(t *testing.T) {
	p := New(Config{Enabled: true, Path: "/keel/panel"})
	app := fiber.New()
	app.Use(p.RequestMiddleware())
	app.Get("/*", func(c *fiber.Ctx) error { return c.SendStatus(200) })

	paths := []string{"/api/bootstrap", "/api/export/persons-csv", "/x", "/api/census/records/abc"}
	for i, path := range paths {
		req := httptest.NewRequest("GET", path, nil)
		req.Header.Set("X-Request-ID", "req-"+strings.Repeat("r", i))
		if _, err := app.Test(req, -1); err != nil {
			t.Fatal(err)
		}
	}
	entries := p.requests.snapshot()
	got := map[string]bool{}
	for _, e := range entries {
		got[e.Path] = true
		if !strings.HasPrefix(e.RequestID, "req-") || e.Method != "GET" {
			t.Errorf("corrupted entry: %+v", e)
		}
	}
	for _, path := range paths {
		if !got[path] {
			t.Errorf("path %q missing or corrupted; entries: %v", path, got)
		}
	}
}
