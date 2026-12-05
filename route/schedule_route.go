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

// createSchedule godoc
//
// @Summary      Membuat jadwal praktik dokter
// @Description  Akses: admin (permission schedule:create).
// @Tags         schedules
// @Accept       json
// @Produce      json
// @Param        body  body      model.CreateScheduleRequest  true  "Data jadwal praktik"
// @Success      201   {object}  helper.WebResponse{data=model.Schedule}
// @Failure      400   {object}  helper.ErrorResponse  "Validasi gagal"
// @Failure      401   {object}  helper.ErrorResponse  "Belum terautentikasi"
// @Failure      403   {object}  helper.ErrorResponse  "Tidak memiliki izin"
// @Security     BearerAuth
// @Router       /schedules [post]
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

// updateSchedule godoc
//
// @Summary      Memperbarui jadwal dan kuota praktik dokter
// @Description  Akses: admin (permission schedule:update). Menggunakan optimistic locking berbasis field version.
// @Tags         schedules
// @Accept       json
// @Produce      json
// @Param        id    path      int                          true  "ID jadwal"
// @Param        body  body      model.UpdateScheduleRequest  true  "Data jadwal dan version terbaru"
// @Success      200   {object}  helper.WebResponse{data=model.Schedule}
// @Failure      400   {object}  helper.ErrorResponse  "Validasi gagal"
// @Failure      401   {object}  helper.ErrorResponse  "Belum terautentikasi"
// @Failure      403   {object}  helper.ErrorResponse  "Tidak memiliki izin"
// @Failure      404   {object}  helper.ErrorResponse  "Jadwal tidak ditemukan"
// @Failure      409   {object}  helper.ErrorResponse  "Konflik versi atau kuota di bawah jumlah booking"
// @Security     BearerAuth
// @Router       /schedules/{id} [patch]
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

// listSchedules godoc
//
// @Summary      Daftar jadwal praktik dokter
// @Description  Akses: semua role terautentikasi (permission schedule:list).
// @Tags         schedules
// @Produce      json
// @Param        doctor_id  query     int     false  "Filter berdasarkan ID dokter"
// @Param        date       query     string  false  "Filter berdasarkan tanggal (YYYY-MM-DD)"
// @Success      200        {object}  helper.WebResponse{data=[]model.Schedule}
// @Failure      400        {object}  helper.ErrorResponse  "Parameter query tidak valid"
// @Failure      401        {object}  helper.ErrorResponse  "Belum terautentikasi"
// @Security     BearerAuth
// @Router       /schedules [get]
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

// getSchedule godoc
//
// @Summary      Detail jadwal praktik berdasarkan ID
// @Description  Akses: semua role terautentikasi (permission schedule:list).
// @Tags         schedules
// @Produce      json
// @Param        id   path      int  true  "ID jadwal"
// @Success      200  {object}  helper.WebResponse{data=model.Schedule}
// @Failure      400  {object}  helper.ErrorResponse  "ID jadwal tidak valid"
// @Failure      401  {object}  helper.ErrorResponse  "Belum terautentikasi"
// @Failure      404  {object}  helper.ErrorResponse  "Jadwal tidak ditemukan"
// @Security     BearerAuth
// @Router       /schedules/{id} [get]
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
