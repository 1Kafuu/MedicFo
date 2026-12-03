package route

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"medicfo/helper"
)

// healthCheck godoc
//
// @Summary      Health check server dan PostgreSQL
// @Description  Akses: publik. Memeriksa kesiapan HTTP server dan koneksi PostgreSQL dengan timeout 2 detik.
// @Tags         health
// @Produce      json
// @Success      200  {object}  helper.WebResponse
// @Failure      503  {object}  helper.ErrorResponse  "PostgreSQL tidak tersedia"
// @Router       /health [get]
func healthCheck(pool *pgxpool.Pool) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.UserContext(), 2*time.Second)
		defer cancel()

		if err := pool.Ping(ctx); err != nil {
			return helper.ErrServiceUnavailable
		}
		body, status := helper.Ok(
			fiber.StatusOK,
			"server dan PostgreSQL berjalan",
			nil,
			nil,
		)

		return c.Status(status).Type("json").SendString(body)
	}
}
