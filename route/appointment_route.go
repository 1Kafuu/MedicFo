package route

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"medicfo/app/model"
	"medicfo/app/service"
	"medicfo/helper"
	"medicfo/middleware"
)

// RegisterAppointment memasang semua endpoint /appointments.
func RegisterAppointment(api fiber.Router, deps Dependencies) {
	appointments := api.Group("/appointments", middleware.RequireAuth(deps.JWT))
	appointments.Post("/", middleware.RequireJSON,
		middleware.RequirePermission(deps.Permissions, "appointment:create"),
		createAppointment(deps.AppointmentService))
	// /me harus didaftarkan sebelum rute berparameter.
	appointments.Get("/me", middleware.RequirePermission(deps.Permissions, "appointment:read"),
		listMyAppointments(deps.AppointmentService))
	appointments.Get("/", middleware.RequirePermission(deps.Permissions, "appointment:read"),
		listAppointments(deps.AppointmentService))
	appointments.Delete("/:id", middleware.RequirePermission(deps.Permissions, "appointment:cancel"),
		cancelAppointment(deps.AppointmentService))
	appointments.Patch("/:id/status", middleware.RequireJSON,
		middleware.RequirePermission(deps.Permissions, "appointment:status"),
		updateAppointmentStatus(deps.AppointmentService))
}

// createAppointment: POST /api/v1/appointments (201)
func createAppointment(svc *service.AppointmentService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		user, ok := helper.CurrentUser(c)
		if !ok {
			return helper.ErrUnauthorized
		}
		var req model.CreateAppointmentRequest
		if err := c.BodyParser(&req); err != nil {
			return helper.ErrBadRequest
		}
		created, err := svc.Create(c.Context(), user, req)
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusCreated, "appointment created", created)
	}
}

// cancelAppointment: DELETE /api/v1/appointments/:id (200)
func cancelAppointment(svc *service.AppointmentService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		user, ok := helper.CurrentUser(c)
		if !ok {
			return helper.ErrUnauthorized
		}
		id, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil || id <= 0 {
			return helper.ErrBadRequest
		}
		cancelled, err := svc.Cancel(c.Context(), user, id)
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "appointment cancelled", cancelled)
	}
}

// listMyAppointments: GET /api/v1/appointments/me (200)
func listMyAppointments(svc *service.AppointmentService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		user, ok := helper.CurrentUser(c)
		if !ok {
			return helper.ErrUnauthorized
		}
		items, err := svc.ListMine(c.Context(), user)
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "ok", items)
	}
}

// listAppointments: GET /api/v1/appointments?schedule_id=&date= (200)
func listAppointments(svc *service.AppointmentService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		user, ok := helper.CurrentUser(c)
		if !ok {
			return helper.ErrUnauthorized
		}
		var scheduleID *int64
		if raw := c.Query("schedule_id"); raw != "" {
			id, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || id <= 0 {
				return helper.ErrBadRequest
			}
			scheduleID = &id
		}
		items, err := svc.ListBySchedule(c.Context(), user, scheduleID, c.Query("date"))
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "ok", items)
	}
}

// updateAppointmentStatus: PATCH /api/v1/appointments/:id/status (200)
func updateAppointmentStatus(svc *service.AppointmentService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		user, ok := helper.CurrentUser(c)
		if !ok {
			return helper.ErrUnauthorized
		}
		id, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil || id <= 0 {
			return helper.ErrBadRequest
		}
		var req model.UpdateAppointmentStatusRequest
		if err := c.BodyParser(&req); err != nil {
			return helper.ErrBadRequest
		}
		updated, err := svc.UpdateStatus(c.Context(), user, id, req)
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "appointment status updated", updated)
	}
}
