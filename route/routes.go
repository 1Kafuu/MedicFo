package route

import (
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"medicfo/app/service"
	"medicfo/helper"
)

type Dependencies struct {
	Pool                *pgxpool.Pool
	JWT                 *helper.JWTManager
	AuthService         *service.AuthService
	DoctorService       *service.DoctorService
	NotificationService *service.NotificationService
	Permissions         *helper.PermissionSet
	ScheduleService     *service.ScheduleService
	AppointmentService  *service.AppointmentService
}

// Register memasang seluruh API di bawah /api/v1.
func Register(app *fiber.App, deps Dependencies) {
	api := app.Group("/api/v1")
	api.Get("/health", healthCheck(deps.Pool))
	RegisterAuth(api, deps)
	RegisterDoctor(api, deps)
	RegisterSchedule(api, deps)
	RegisterAppointment(api, deps)
	RegisterNotification(api, deps)
	RegisterAdmin(api, deps)
}

// ErrorHandler memetakan SEMUA error menjadi envelope di satu tempat.
func ErrorHandler(c *fiber.Ctx, err error) error {
	body, status := helper.FromError(err)
	return c.Status(status).Type("json").SendString(body)
}
