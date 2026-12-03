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
