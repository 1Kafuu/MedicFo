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

func getMedicalRecordsSummary(svc *service.AnalyticsService) fiber.Handler {
	return getTopDiagnoses(svc)
}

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
