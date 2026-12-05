package route

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"medicfo/app/service"
	"medicfo/helper"
	"medicfo/middleware"
)

func RegisterAnalytics(api fiber.Router, deps Dependencies) {
	if deps.AnalyticsService == nil {
		return
	}

	api.Get("/doctors/:id/reviews/summary", getDoctorReviewSummary(deps.AnalyticsService))

	reports := api.Group("/reports", middleware.RequireAuth(deps.JWT))
	reports.Get("/top-diagnoses",
		middleware.RequirePermission(deps.Permissions, "report:read"),
		getTopDiagnoses(deps.AnalyticsService))
	reports.Get("/medical-records/summary",
		middleware.RequirePermission(deps.Permissions, "report:read"),
		getMedicalRecordsSummary(deps.AnalyticsService))
	reports.Get("/doctor-ratings",
		middleware.RequirePermission(deps.Permissions, "report:read"),
		getDoctorRatingsReport(deps.AnalyticsService))
}

// getTopDiagnoses godoc
//
// @Summary      Statistik diagnosis penyakit dan rekap periode
// @Description  Akses: doctor dan admin (permission report:read). Menggunakan MongoDB Aggregation Pipeline ($match + $facet).
// @Tags         analytics
// @Produce      json
// @Param        limit      query     int     false  "Batas jumlah top diagnosis (1-50)"  default(10)
// @Param        from       query     string  false  "Tanggal awal (YYYY-MM-DD)"
// @Param        to         query     string  false  "Tanggal akhir (YYYY-MM-DD)"
// @Param        period     query     string  false  "Unit periode rekap: day atau month"  default(day)
// @Param        doctor_id  query     int     false  "Filter berdasarkan ID dokter"
// @Success      200        {object}  helper.WebResponse{data=model.DiagnosisReport}
// @Failure      400        {object}  helper.ErrorResponse  "Parameter tanggal atau periode tidak valid"
// @Failure      401        {object}  helper.ErrorResponse  "Belum terautentikasi"
// @Failure      403        {object}  helper.ErrorResponse  "Hanya doctor dan admin yang dapat mengakses"
// @Failure      503        {object}  helper.ErrorResponse  "Koneksi MongoDB tidak tersedia"
// @Security     BearerAuth
// @Router       /reports/top-diagnoses [get]
func getTopDiagnoses(svc *service.AnalyticsService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authUser, ok := helper.CurrentUser(c)
		if !ok {
			return helper.ErrUnauthorized
		}

		doctorID, err := parseOptionalPositiveInt64(c.Query("doctor_id"))
		if err != nil {
			return helper.ErrBadRequest
		}

		report, err := svc.GetDiagnosisReport(
			c.Context(),
			authUser,
			c.QueryInt("limit", 0),
			c.Query("from"),
			c.Query("to"),
			c.Query("period"),
			doctorID,
		)
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "ok", report)
	}
}

// getMedicalRecordsSummary godoc
//
// @Summary      Ringkasan rekam medis dan rekap diagnosis per periode
// @Description  Akses: doctor dan admin (permission report:read). Menggunakan MongoDB Aggregation Pipeline.
// @Tags         analytics
// @Produce      json
// @Param        limit      query     int     false  "Batas jumlah diagnosis (1-50)"  default(10)
// @Param        from       query     string  false  "Tanggal awal (YYYY-MM-DD)"
// @Param        to         query     string  false  "Tanggal akhir (YYYY-MM-DD)"
// @Param        period     query     string  false  "Unit periode rekap: day atau month"  default(day)
// @Param        doctor_id  query     int     false  "Filter berdasarkan ID dokter"
// @Success      200        {object}  helper.WebResponse{data=model.DiagnosisReport}
// @Failure      400        {object}  helper.ErrorResponse  "Parameter tanggal atau periode tidak valid"
// @Failure      401        {object}  helper.ErrorResponse  "Belum terautentikasi"
// @Failure      403        {object}  helper.ErrorResponse  "Hanya doctor dan admin yang dapat mengakses"
// @Failure      503        {object}  helper.ErrorResponse  "Koneksi MongoDB tidak tersedia"
// @Security     BearerAuth
// @Router       /reports/medical-records/summary [get]
func getMedicalRecordsSummary(svc *service.AnalyticsService) fiber.Handler {
	return getTopDiagnoses(svc)
}

// getDoctorRatingsReport godoc
//
// @Summary      Ringkasan rating dan jumlah ulasan per dokter
// @Description  Akses: doctor dan admin (permission report:read). Menggunakan MongoDB Aggregation Pipeline ($facet).
// @Tags         analytics
// @Produce      json
// @Param        doctor_id  query     int     false  "Filter berdasarkan ID dokter"
// @Param        from       query     string  false  "Tanggal awal (YYYY-MM-DD)"
// @Param        to         query     string  false  "Tanggal akhir (YYYY-MM-DD)"
// @Success      200        {object}  helper.WebResponse{data=model.DoctorRatingsReport}
// @Failure      400        {object}  helper.ErrorResponse  "Parameter tanggal atau doctor_id tidak valid"
// @Failure      401        {object}  helper.ErrorResponse  "Belum terautentikasi"
// @Failure      403        {object}  helper.ErrorResponse  "Hanya doctor dan admin yang dapat mengakses"
// @Failure      503        {object}  helper.ErrorResponse  "Koneksi MongoDB tidak tersedia"
// @Security     BearerAuth
// @Router       /reports/doctor-ratings [get]
func getDoctorRatingsReport(svc *service.AnalyticsService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authUser, ok := helper.CurrentUser(c)
		if !ok {
			return helper.ErrUnauthorized
		}

		doctorID, err := parseOptionalPositiveInt64(c.Query("doctor_id"))
		if err != nil {
			return helper.ErrBadRequest
		}

		report, err := svc.GetDoctorRatingsReport(
			c.Context(),
			authUser,
			doctorID,
			c.Query("from"),
			c.Query("to"),
		)
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "ok", report)
	}
}

// getDoctorReviewSummary godoc
//
// @Summary      Ringkasan rating dan tag terpopuler satu dokter
// @Description  Akses: publik. Mengembalikan rata-rata rating, jumlah ulasan, distribusi bintang 1-5, dan tag terpopuler dokter.
// @Tags         reviews
// @Produce      json
// @Param        id   path      int  true  "ID dokter"
// @Success      200  {object}  helper.WebResponse{data=model.DoctorRatingsReport}
// @Failure      400  {object}  helper.ErrorResponse  "ID dokter tidak valid"
// @Failure      404  {object}  helper.ErrorResponse  "Dokter tidak ditemukan"
// @Failure      503  {object}  helper.ErrorResponse  "Koneksi MongoDB tidak tersedia"
// @Router       /doctors/{id}/reviews/summary [get]
func getDoctorReviewSummary(svc *service.AnalyticsService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		doctorID, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil || doctorID <= 0 {
			return helper.ErrBadRequest
		}

		report, err := svc.GetDoctorReviewSummary(c.Context(), doctorID)
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "ok", report)
	}
}

func parseOptionalPositiveInt64(raw string) (*int64, error) {
	if raw == "" {
		return nil, nil
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || v <= 0 {
		return nil, helper.ErrBadRequest
	}
	return &v, nil
}
