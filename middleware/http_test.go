package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"

	"medicfo/helper"
)

func TestRequireJSONMethodAndMediaTypeRules(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: func(c *fiber.Ctx, err error) error {
		body, status := helper.FromError(err)
		return c.Status(status).Type("json").SendString(body)
	}})
	ok := func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusNoContent) }
	app.Get("/get", RequireJSON, ok)
	app.Delete("/delete", RequireJSON, ok)
	app.Post("/post", RequireJSON, ok)
	app.Patch("/patch", RequireJSON, ok)

	tests := []struct {
		name        string
		method      string
		path        string
		contentType string
		wantStatus  int
	}{
		{name: "GET without content type", method: fiber.MethodGet, path: "/get", wantStatus: fiber.StatusNoContent},
		{name: "DELETE without content type", method: fiber.MethodDelete, path: "/delete", wantStatus: fiber.StatusNoContent},
		{name: "POST without content type", method: fiber.MethodPost, path: "/post", wantStatus: fiber.StatusUnsupportedMediaType},
		{name: "PATCH with wrong content type", method: fiber.MethodPatch, path: "/patch", contentType: "text/plain", wantStatus: fiber.StatusUnsupportedMediaType},
		{name: "POST with JSON charset", method: fiber.MethodPost, path: "/post", contentType: "application/json; charset=utf-8", wantStatus: fiber.StatusNoContent},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			if tt.contentType != "" {
				req.Header.Set(fiber.HeaderContentType, tt.contentType)
			}
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("request: %v", err)
			}
			if resp.StatusCode != tt.wantStatus {
				t.Fatalf("status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}
		})
	}
}
