package route

import (
	"github.com/gofiber/fiber/v2"

	"medicfo/app/service"
	"medicfo/helper"
	"medicfo/middleware"
)

func RegisterReport(api fiber.Router, deps Dependencies) {
	reports := api.Group("/reports", middleware.RequireAuth(deps.JWT))
	reports.Get("/appointments",
		middleware.RequirePermission(deps.Permissions, "report:export"),
		listAppointmentReport(deps.ReportService),
	)
}

// listAppointmentReport godoc
//
// @Summary      Ekspor laporan antrean harian
// @Description  Akses: admin dan receptionist (permission report:export). Format dipilih dari header Accept: application/json atau text/csv.
// @Tags         reports
// @Produce      json
// @Produce      text/csv
// @Param        date  query     string  true  "Tanggal kunjungan (YYYY-MM-DD)"
// @Success      200   {object}  helper.WebResponse{data=[]model.AppointmentReport}
// @Failure      400   {object}  helper.ErrorResponse  "Tanggal tidak valid"
// @Failure      401   {object}  helper.ErrorResponse  "Belum terautentikasi"
// @Failure      403   {object}  helper.ErrorResponse  "Tidak memiliki izin"
// @Failure      406   {object}  helper.ErrorResponse  "Format Accept tidak didukung"
// @Security     BearerAuth
// @Router       /reports/appointments [get]
func listAppointmentReport(svc *service.ReportService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Format dipilih lebih dulu: format yang tidak didukung tidak perlu
		// membebani database dengan query yang akan dibuang.
		format, err := helper.Negotiate(c, helper.FormatJSON, helper.FormatCSV)
		if err != nil {
			return err
		}
		items, err := svc.ListAppointmentsByDate(c.Context(), c.Query("date"))
		if err != nil {
			return err
		}
		if format == helper.FormatCSV {
			return helper.WriteAppointmentReportCSV(c, items)
		}
		return respond(c, fiber.StatusOK, "ok", items)
	}
}
