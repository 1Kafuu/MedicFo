package route

import (
	"github.com/gofiber/fiber/v2"

	"medicfo/app/model"
	"medicfo/app/service"
	"medicfo/helper"
	"medicfo/middleware"
)

func RegisterDoctor(api fiber.Router, deps Dependencies) {
	doctors := api.Group("/doctors")
	doctors.Post("/",
		middleware.RequireAuth(deps.JWT),
		middleware.RequireJSON,
		middleware.RequirePermission(deps.Permissions, "doctor:create"),
		createDoctor(deps.DoctorService))
	doctors.Patch("/:id",
		middleware.RequireAuth(deps.JWT),
		middleware.RequireJSON,
		middleware.RequirePermission(deps.Permissions, "doctor:update"),
		updateDoctor(deps.DoctorService))
	doctors.Get("/",
		middleware.RequireAuth(deps.JWT),
		middleware.RequirePermission(deps.Permissions, "doctor:list"),
		listDoctors(deps.DoctorService))
	doctors.Get("/:id",
		middleware.RequireAuth(deps.JWT),
		middleware.RequirePermission(deps.Permissions, "doctor:list"),
		getDoctor(deps.DoctorService))
}

// createDoctor godoc
//
// @Summary      Membuat profil dokter
// @Description  Akses: admin (permission doctor:create). Menghubungkan user ber-role doctor dengan profil dokter.
// @Tags         doctors
// @Accept       json
// @Produce      json
// @Param        body  body      model.CreateDoctorRequest  true  "Data profil dokter"
// @Success      201   {object}  helper.WebResponse{data=model.Doctor}
// @Failure      400   {object}  helper.ErrorResponse  "Validasi gagal"
// @Failure      401   {object}  helper.ErrorResponse  "Belum terautentikasi"
// @Failure      403   {object}  helper.ErrorResponse  "Tidak memiliki izin"
// @Failure      409   {object}  helper.ErrorResponse  "User sudah memiliki profil dokter"
// @Security     BearerAuth
// @Router       /doctors [post]
func createDoctor(svc *service.DoctorService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req model.CreateDoctorRequest
		if err := c.BodyParser(&req); err != nil {
			return helper.ErrBadRequest
		}

		doctor, err := svc.Create(c.Context(), req)
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusCreated, "doctor created", doctor)
	}
}

// updateDoctor godoc
//
// @Summary      Memperbarui profil dokter
// @Description  Akses: admin (permission doctor:update).
// @Tags         doctors
// @Accept       json
// @Produce      json
// @Param        id    path      int                        true  "ID dokter"
// @Param        body  body      model.UpdateDoctorRequest  true  "Data perubahan dokter"
// @Success      200   {object}  helper.WebResponse{data=model.Doctor}
// @Failure      400   {object}  helper.ErrorResponse  "Validasi gagal"
// @Failure      401   {object}  helper.ErrorResponse  "Belum terautentikasi"
// @Failure      403   {object}  helper.ErrorResponse  "Tidak memiliki izin"
// @Failure      404   {object}  helper.ErrorResponse  "Dokter tidak ditemukan"
// @Security     BearerAuth
// @Router       /doctors/{id} [patch]
func updateDoctor(svc *service.DoctorService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id, err := c.ParamsInt("id")
		if err != nil || id <= 0 {
			return helper.ErrBadRequest
		}

		var req model.UpdateDoctorRequest
		if err := c.BodyParser(&req); err != nil {
			return helper.ErrBadRequest
		}

		doctor, err := svc.Update(c.Context(), int64(id), req)
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "doctor updated", doctor)
	}
}

// listDoctors godoc
//
// @Summary      Daftar dokter dengan cursor pagination
// @Description  Akses: semua role terautentikasi (permission doctor:list).
// @Tags         doctors
// @Produce      json
// @Param        limit   query     int     false  "Batas jumlah per halaman (1-50)"  default(10)
// @Param        cursor  query     string  false  "Cursor halaman berikutnya"
// @Success      200     {object}  helper.WebResponse{data=model.DoctorPage}
// @Failure      400     {object}  helper.ErrorResponse  "Cursor tidak valid"
// @Failure      401     {object}  helper.ErrorResponse  "Belum terautentikasi"
// @Security     BearerAuth
// @Router       /doctors [get]
func listDoctors(svc *service.DoctorService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		page, err := svc.List(c.Context(), c.QueryInt("limit", 0), c.Query("cursor"))
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "ok", page)
	}
}

// getDoctor godoc
//
// @Summary      Detail dokter berdasarkan ID
// @Description  Akses: semua role terautentikasi (permission doctor:list).
// @Tags         doctors
// @Produce      json
// @Param        id   path      int  true  "ID dokter"
// @Success      200  {object}  helper.WebResponse{data=model.Doctor}
// @Failure      400  {object}  helper.ErrorResponse  "ID dokter tidak valid"
// @Failure      401  {object}  helper.ErrorResponse  "Belum terautentikasi"
// @Failure      404  {object}  helper.ErrorResponse  "Dokter tidak ditemukan"
// @Security     BearerAuth
// @Router       /doctors/{id} [get]
func getDoctor(svc *service.DoctorService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id, err := c.ParamsInt("id")
		if err != nil || id <= 0 {
			return helper.ErrBadRequest
		}

		doctor, err := svc.Get(c.Context(), int64(id))
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "ok", doctor)
	}
}
