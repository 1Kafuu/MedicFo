package route

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"medicfo/app/model"
	"medicfo/app/service"
	"medicfo/helper"
	"medicfo/middleware"
)

func RegisterSchedule(api fiber.Router, deps Dependencies) {
	schedules := api.Group("/schedules", middleware.RequireAuth(deps.JWT))
	schedules.Post("/", middleware.RequireJSON,
		middleware.RequirePermission(deps.Permissions, "schedule:create"),
		createSchedule(deps.ScheduleService))
	schedules.Patch("/:id", middleware.RequireJSON,
		middleware.RequirePermission(deps.Permissions, "schedule:update"),
		updateSchedule(deps.ScheduleService))
	schedules.Get("/", middleware.RequirePermission(deps.Permissions, "schedule:list"),
		listSchedules(deps.ScheduleService))
	schedules.Get("/:id", middleware.RequirePermission(deps.Permissions, "schedule:list"),
		getSchedule(deps.ScheduleService))
}

func createSchedule(svc *service.ScheduleService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req model.CreateScheduleRequest
		if err := c.BodyParser(&req); err != nil {
			return helper.ErrBadRequest
		}
		created, err := svc.Create(c.Context(), req)
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusCreated, "schedule created", created)
	}
}

func updateSchedule(svc *service.ScheduleService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil || id <= 0 {
			return helper.ErrBadRequest
		}
		var req model.UpdateScheduleRequest
		if err := c.BodyParser(&req); err != nil {
			return helper.ErrBadRequest
		}
		updated, err := svc.Update(c.Context(), id, req)
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "schedule updated", updated)
	}
}

func listSchedules(svc *service.ScheduleService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var doctorID *int64
		if raw := c.Query("doctor_id"); raw != "" {
			id, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || id <= 0 {
				return helper.ErrBadRequest
			}
			doctorID = &id
		}
		items, err := svc.List(c.Context(), doctorID, c.Query("date"))
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "ok", items)
	}
}

func getSchedule(svc *service.ScheduleService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil || id <= 0 {
			return helper.ErrBadRequest
		}
		schedule, err := svc.Get(c.Context(), id)
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "ok", schedule)
	}
}
