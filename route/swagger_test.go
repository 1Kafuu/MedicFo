package route_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"

	_ "medicfo/docs"
	"medicfo/route"
)

func TestSwaggerEndpoint(t *testing.T) {
	t.Run("enabled serves swagger index", func(t *testing.T) {
		app := fiber.New(fiber.Config{ErrorHandler: route.ErrorHandler})
		route.Register(app, route.Dependencies{EnableSwagger: true})

		req := httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
		resp, err := app.Test(req, -1)
		if err != nil {
			t.Fatalf("GET /swagger/index.html: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		body, _ := io.ReadAll(resp.Body)
		if len(body) == 0 {
			t.Fatal("swagger html body is empty")
		}
	})

	t.Run("disabled returns 404", func(t *testing.T) {
		app := fiber.New(fiber.Config{ErrorHandler: route.ErrorHandler})
		route.Register(app, route.Dependencies{EnableSwagger: false})

		req := httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
		resp, err := app.Test(req, -1)
		if err != nil {
			t.Fatalf("GET /swagger/index.html: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", resp.StatusCode)
		}
	})
}
