//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	"medicfo/app/model"
	"medicfo/app/repository"
	"medicfo/app/service"
)

func TestReportIncludesCheckedInAt(t *testing.T) {
	resetTest(t)
	ctx := context.Background()
	dateText, date := appointmentDate()

	patientID := insertUser(t, "report-patient", "patient")
	doctorUserID := insertUser(t, "report-doctor", "doctor")
	doctorID := insertDoctor(t, doctorUserID, "Dr Report")
	scheduleID := insertSchedule(t, doctorID, date, 2)

	appointments := newAppointmentService()
	created, err := appointments.Create(ctx, model.AuthUser{UserID: patientID, Role: "patient"}, model.CreateAppointmentRequest{
		ScheduleID:      scheduleID,
		AppointmentDate: dateText,
	})
	if err != nil {
		t.Fatalf("create appointment: %v", err)
	}

	reports := service.NewReportService(repository.NewReportRepository(testPool))

	before, err := reports.ListAppointmentsByDate(ctx, dateText)
	if err != nil {
		t.Fatalf("report before check-in: %v", err)
	}
	if len(before) != 1 {
		t.Fatalf("report before check-in returned %d rows, want 1", len(before))
	}
	if before[0].CheckedInAt != "" {
		t.Fatalf("checked_in_at before check-in = %q, want empty", before[0].CheckedInAt)
	}

	if _, err := appointments.UpdateStatus(ctx, model.AuthUser{Role: "receptionist"}, created.ID,
		model.UpdateAppointmentStatusRequest{Status: model.AppointmentCheckedIn}); err != nil {
		t.Fatalf("update status to checked_in: %v", err)
	}

	after, err := reports.ListAppointmentsByDate(ctx, dateText)
	if err != nil {
		t.Fatalf("report after check-in: %v", err)
	}
	if len(after) != 1 {
		t.Fatalf("report after check-in returned %d rows, want 1", len(after))
	}
	if after[0].Status != model.AppointmentCheckedIn {
		t.Errorf("status = %q, want %q", after[0].Status, model.AppointmentCheckedIn)
	}
	if after[0].CheckedInAt == "" {
		t.Fatal("checked_in_at after check-in is empty")
	}
	if _, err := time.Parse(time.RFC3339, after[0].CheckedInAt); err != nil {
		t.Fatalf("checked_in_at = %q, want RFC3339: %v", after[0].CheckedInAt, err)
	}
}
