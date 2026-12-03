package route

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"medicfo/app/model"
	"medicfo/app/service"
	"medicfo/helper"
	"medicfo/middleware"
)

func RegisterMedicalRecord(api fiber.Router, deps Dependencies) {
	if deps.MedicalRecordService == nil {
		return
	}

	records := api.Group("/medical-records", middleware.RequireAuth(deps.JWT))
	records.Post("/",
		middleware.RequireJSON,
		middleware.RequirePermission(deps.Permissions, "medical_record:write"),
		createMedicalRecord(deps.MedicalRecordService))
	records.Patch("/:id",
		middleware.RequireJSON,
		middleware.RequirePermission(deps.Permissions, "medical_record:write"),
		updateMedicalRecord(deps.MedicalRecordService))
	records.Get("/mine", listMyMedicalRecords(deps.MedicalRecordService))
	records.Get("/patient/:id", listPatientMedicalRecords(deps.MedicalRecordService))
	records.Get("/appointment/:id", getMedicalRecordByAppointment(deps.MedicalRecordService))
	records.Get("/:id", getMedicalRecordByID(deps.MedicalRecordService))
}

// createMedicalRecord godoc
//
// @Summary      Membuat rekam medis elektronik (RME)
// @Description  Akses: doctor (permission medical_record:write). Dokter hanya dapat membuat RME untuk appointment miliknya yang berstatus checked_in atau completed.
// @Tags         medical-records
// @Accept       json
// @Produce      json
// @Param        body  body      model.CreateMedicalRecordRequest  true  "Data rekam medis"
// @Success      201   {object}  helper.WebResponse{data=model.MedicalRecord}
// @Failure      400   {object}  helper.ErrorResponse  "Validasi gagal"
// @Failure      401   {object}  helper.ErrorResponse  "Belum terautentikasi"
// @Failure      403   {object}  helper.ErrorResponse  "Tidak memiliki izin atau bukan dokter pemilik appointment"
// @Failure      404   {object}  helper.ErrorResponse  "Appointment tidak ditemukan"
// @Failure      409   {object}  helper.ErrorResponse  "Rekam medis untuk appointment ini sudah ada"
// @Failure      503   {object}  helper.ErrorResponse  "Koneksi MongoDB atau dependency tidak tersedia"
// @Security     BearerAuth
// @Router       /medical-records [post]
func createMedicalRecord(svc *service.MedicalRecordService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authUser, ok := helper.CurrentUser(c)
		if !ok {
			return helper.ErrUnauthorized
		}

		var req model.CreateMedicalRecordRequest
		if err := c.BodyParser(&req); err != nil {
			return helper.ErrBadRequest
		}

		record, err := svc.Create(c.Context(), authUser, req)
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusCreated, "medical record created", record)
	}
}

// updateMedicalRecord godoc
//
// @Summary      Memperbarui rekam medis elektronik (RME)
// @Description  Akses: doctor (permission medical_record:write). Hanya dokter pemilik rekam medis yang dapat mengubahnya.
// @Tags         medical-records
// @Accept       json
// @Produce      json
// @Param        id    path      string                            true  "ObjectId rekam medis (24 hex)"
// @Param        body  body      model.UpdateMedicalRecordRequest  true  "Data perubahan rekam medis"
// @Success      200   {object}  helper.WebResponse{data=model.MedicalRecord}
// @Failure      400   {object}  helper.ErrorResponse  "ID atau body tidak valid"
// @Failure      401   {object}  helper.ErrorResponse  "Belum terautentikasi"
// @Failure      403   {object}  helper.ErrorResponse  "Bukan dokter pemilik rekam medis"
// @Failure      404   {object}  helper.ErrorResponse  "Rekam medis tidak ditemukan"
// @Failure      503   {object}  helper.ErrorResponse  "Koneksi MongoDB tidak tersedia"
// @Security     BearerAuth
// @Router       /medical-records/{id} [patch]
func updateMedicalRecord(svc *service.MedicalRecordService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authUser, ok := helper.CurrentUser(c)
		if !ok {
			return helper.ErrUnauthorized
		}

		var req model.UpdateMedicalRecordRequest
		if err := c.BodyParser(&req); err != nil {
			return helper.ErrBadRequest
		}

		record, err := svc.Update(c.Context(), authUser, c.Params("id"), req)
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "medical record updated", record)
	}
}

// getMedicalRecordByID godoc
//
// @Summary      Detail rekam medis berdasarkan ID
// @Description  Akses: doctor/admin (semua RME) atau patient (hanya RME miliknya sendiri).
// @Tags         medical-records
// @Produce      json
// @Param        id   path      string  true  "ObjectId rekam medis (24 hex)"
// @Success      200  {object}  helper.WebResponse{data=model.MedicalRecord}
// @Failure      400  {object}  helper.ErrorResponse  "ID tidak valid"
// @Failure      401  {object}  helper.ErrorResponse  "Belum terautentikasi"
// @Failure      403  {object}  helper.ErrorResponse  "Tidak diizinkan membaca rekam medis pasien lain"
// @Failure      404  {object}  helper.ErrorResponse  "Rekam medis tidak ditemukan"
// @Failure      503  {object}  helper.ErrorResponse  "Koneksi MongoDB tidak tersedia"
// @Security     BearerAuth
// @Router       /medical-records/{id} [get]
func getMedicalRecordByID(svc *service.MedicalRecordService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authUser, ok := helper.CurrentUser(c)
		if !ok {
			return helper.ErrUnauthorized
		}

		record, err := svc.GetByID(c.Context(), authUser, c.Params("id"))
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "ok", record)
	}
}

// getMedicalRecordByAppointment godoc
//
// @Summary      Detail rekam medis berdasarkan appointment ID
// @Description  Akses: doctor/admin (semua RME) atau patient (hanya RME miliknya sendiri).
// @Tags         medical-records
// @Produce      json
// @Param        id   path      int  true  "ID appointment"
// @Success      200  {object}  helper.WebResponse{data=model.MedicalRecord}
// @Failure      400  {object}  helper.ErrorResponse  "ID appointment tidak valid"
// @Failure      401  {object}  helper.ErrorResponse  "Belum terautentikasi"
// @Failure      403  {object}  helper.ErrorResponse  "Tidak diizinkan membaca rekam medis pasien lain"
// @Failure      404  {object}  helper.ErrorResponse  "Rekam medis tidak ditemukan"
// @Failure      503  {object}  helper.ErrorResponse  "Koneksi MongoDB tidak tersedia"
// @Security     BearerAuth
// @Router       /medical-records/appointment/{id} [get]
func getMedicalRecordByAppointment(svc *service.MedicalRecordService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authUser, ok := helper.CurrentUser(c)
		if !ok {
			return helper.ErrUnauthorized
		}

		appointmentID, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil || appointmentID <= 0 {
			return helper.ErrBadRequest
		}

		record, err := svc.GetByAppointmentID(c.Context(), authUser, appointmentID)
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "ok", record)
	}
}

// listPatientMedicalRecords godoc
//
// @Summary      Riwayat rekam medis pasien berdasarkan patient ID
// @Description  Akses: doctor/admin (semua pasien) atau patient (hanya miliknya sendiri dengan ownership check).
// @Tags         medical-records
// @Produce      json
// @Param        id      path      int     true   "ID pasien"
// @Param        limit   query     int     false  "Batas jumlah per halaman (1-50)"  default(10)
// @Param        before  query     string  false  "Cursor ObjectId halaman berikutnya"
// @Success      200     {object}  helper.WebResponse{data=model.MedicalRecordPage}
// @Failure      400     {object}  helper.ErrorResponse  "Parameter tidak valid"
// @Failure      401     {object}  helper.ErrorResponse  "Belum terautentikasi"
// @Failure      403     {object}  helper.ErrorResponse  "Tidak diizinkan membaca rekam medis pasien lain"
// @Failure      503     {object}  helper.ErrorResponse  "Koneksi MongoDB tidak tersedia"
// @Security     BearerAuth
// @Router       /medical-records/patient/{id} [get]
func listPatientMedicalRecords(svc *service.MedicalRecordService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authUser, ok := helper.CurrentUser(c)
		if !ok {
			return helper.ErrUnauthorized
		}

		patientID, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil || patientID <= 0 {
			return helper.ErrBadRequest
		}

		page, err := svc.ListByPatient(
			c.Context(),
			authUser,
			patientID,
			c.QueryInt("limit", 0),
			c.Query("before"),
		)
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "ok", page)
	}
}

// listMyMedicalRecords godoc
//
// @Summary      Riwayat rekam medis milik pasien yang sedang login
// @Description  Akses: patient. Mengembalikan daftar RME milik pengguna saat ini.
// @Tags         medical-records
// @Produce      json
// @Param        limit   query     int     false  "Batas jumlah per halaman (1-50)"  default(10)
// @Param        before  query     string  false  "Cursor ObjectId halaman berikutnya"
// @Success      200     {object}  helper.WebResponse{data=model.MedicalRecordPage}
// @Failure      400     {object}  helper.ErrorResponse  "Parameter tidak valid"
// @Failure      401     {object}  helper.ErrorResponse  "Belum terautentikasi"
// @Failure      503     {object}  helper.ErrorResponse  "Koneksi MongoDB tidak tersedia"
// @Security     BearerAuth
// @Router       /medical-records/mine [get]
func listMyMedicalRecords(svc *service.MedicalRecordService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authUser, ok := helper.CurrentUser(c)
		if !ok {
			return helper.ErrUnauthorized
		}

		page, err := svc.ListMine(
			c.Context(),
			authUser,
			c.QueryInt("limit", 0),
			c.Query("before"),
		)
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "ok", page)
	}
}
