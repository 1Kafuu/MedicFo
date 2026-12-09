package route

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
	"github.com/jackc/pgx/v5/pgxpool"

	"medicfo/app/service"
	"medicfo/helper"
)

type Dependencies struct {
	Pool                 *pgxpool.Pool
	JWT                  *helper.JWTManager
	AuthService          *service.AuthService
	DoctorService        *service.DoctorService
	NotificationService  *service.NotificationService
	Permissions          *helper.PermissionSet
	ScheduleService      *service.ScheduleService
	AppointmentService   *service.AppointmentService
	MedicalRecordService *service.MedicalRecordService
	ReviewService        *service.ReviewService
	AnalyticsService     *service.AnalyticsService
	ReportService        *service.ReportService
	EnableSwagger        bool
}

// Register memasang seluruh API di bawah /api/v1.
func Register(app *fiber.App, deps Dependencies) {
	if deps.EnableSwagger {
		app.Get("/swagger/*", swagger.HandlerDefault)
	}

	api := app.Group("/api/v1")
	api.Get("/health", healthCheck(deps.Pool))
	RegisterAuth(api, deps)
	RegisterDoctor(api, deps)
	RegisterSchedule(api, deps)
	RegisterAppointment(api, deps)
	RegisterNotification(api, deps)
	RegisterAdmin(api, deps)
	RegisterMedicalRecord(api, deps)
	RegisterReview(api, deps)
	RegisterAnalytics(api, deps)
	RegisterReport(api, deps)
}

// ErrorHandler memetakan SEMUA error menjadi envelope di satu tempat.
func ErrorHandler(c *fiber.Ctx, err error) error {
	var fe *fiber.Error
	if errors.As(err, &fe) && fe.Code == fiber.StatusNotFound {
		err = helper.ErrNotFound
	}
	body, status := helper.FromError(err)
	return c.Status(status).Type("json").SendString(body)
}
