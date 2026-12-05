package service

import (
	"encoding/json"
	"testing"
	"time"

	"medicfo/app/model"
)

func TestParseAppointmentDate(t *testing.T) {
	if _, err := ParseAppointmentDate("2026-12-07"); err != nil {
		t.Fatalf("tanggal valid ditolak: %v", err)
	}
	for _, bad := range []string{"", "07-12-2026", "2026/12/07", "2026-13-01", "besok"} {
		if _, err := ParseAppointmentDate(bad); err == nil {
			t.Errorf("tanggal %q seharusnya ditolak", bad)
		}
	}
}

func TestDateMatchesWeekday(t *testing.T) {
	monday, _ := ParseAppointmentDate("2026-12-07")
	if !DateMatchesWeekday(monday, 1) {
		t.Error("2026-12-07 adalah Senin (1)")
	}
	if DateMatchesWeekday(monday, 2) {
		t.Error("2026-12-07 bukan Selasa (2)")
	}
	sunday, _ := ParseAppointmentDate("2026-12-06")
	if !DateMatchesWeekday(sunday, 0) {
		t.Error("2026-12-06 adalah Minggu (0)")
	}
}

func TestIsPastAppointmentDate(t *testing.T) {
	// 2026-12-06 20:00 UTC = 2026-12-07 03:00 WIB, jadi hari ini adalah 7 Desember.
	now := time.Date(2026, 12, 6, 20, 0, 0, 0, time.UTC)

	yesterday, _ := ParseAppointmentDate("2026-12-06")
	today, _ := ParseAppointmentDate("2026-12-07")
	tomorrow, _ := ParseAppointmentDate("2026-12-08")

	if !IsPastAppointmentDate(yesterday, now) {
		t.Error("6 Desember seharusnya sudah lewat (WIB)")
	}
	if IsPastAppointmentDate(today, now) {
		t.Error("7 Desember adalah hari ini (WIB), tidak boleh dianggap lewat")
	}
	if IsPastAppointmentDate(tomorrow, now) {
		t.Error("8 Desember belum lewat")
	}
}

func TestCanCancelAppointment(t *testing.T) {
	if !CanCancelAppointment(model.AppointmentBooked) {
		t.Error("booked boleh dibatalkan")
	}
	for _, status := range []string{model.AppointmentCheckedIn, model.AppointmentCompleted, model.AppointmentCancelled} {
		if CanCancelAppointment(status) {
			t.Errorf("status %s tidak boleh dibatalkan", status)
		}
	}
}

func TestCanTransitionAppointment(t *testing.T) {
	allowed := [][2]string{
		{model.AppointmentBooked, model.AppointmentCheckedIn},
		{model.AppointmentCheckedIn, model.AppointmentCompleted},
	}
	for _, pair := range allowed {
		if !CanTransitionAppointment(pair[0], pair[1]) {
			t.Errorf("%s -> %s seharusnya boleh", pair[0], pair[1])
		}
	}

	denied := [][2]string{
		{model.AppointmentBooked, model.AppointmentCompleted},
		{model.AppointmentBooked, model.AppointmentCancelled},
		{model.AppointmentCheckedIn, model.AppointmentBooked},
		{model.AppointmentCompleted, model.AppointmentCheckedIn},
		{model.AppointmentCancelled, model.AppointmentCheckedIn},
	}
	for _, pair := range denied {
		if CanTransitionAppointment(pair[0], pair[1]) {
			t.Errorf("%s -> %s seharusnya ditolak", pair[0], pair[1])
		}
	}
}

func TestValidateCreateAppointment(t *testing.T) {
	valid := model.CreateAppointmentRequest{ScheduleID: 3, AppointmentDate: "2026-12-07"}
	if errs := ValidateCreateAppointment(valid); len(errs) != 0 {
		t.Fatalf("request valid ditolak: %v", errs)
	}

	errs := ValidateCreateAppointment(model.CreateAppointmentRequest{AppointmentDate: "besok"})
	for _, field := range []string{"scheduleId", "appointmentDate"} {
		if _, ok := errs[field]; !ok {
			t.Errorf("field %s seharusnya error", field)
		}
	}
}

func TestValidateUpdateAppointmentStatus(t *testing.T) {
	for _, ok := range []string{model.AppointmentCheckedIn, model.AppointmentCompleted} {
		if errs := ValidateUpdateAppointmentStatus(model.UpdateAppointmentStatusRequest{Status: ok}); len(errs) != 0 {
			t.Errorf("status %s seharusnya valid: %v", ok, errs)
		}
	}
	for _, bad := range []string{"", "booked", "cancelled", "ngawur"} {
		if errs := ValidateUpdateAppointmentStatus(model.UpdateAppointmentStatusRequest{Status: bad}); len(errs) == 0 {
			t.Errorf("status %q seharusnya ditolak", bad)
		}
	}
}

func TestIsPatientRole(t *testing.T) {
	if !IsPatientRole("patient") {
		t.Error("patient harus boleh booking")
	}
	for _, role := range []string{"doctor", "receptionist", "admin", "", "unknown"} {
		if IsPatientRole(role) {
			t.Errorf("%q bukan patient", role)
		}
	}
}

func TestIsStaffRole(t *testing.T) {
	for _, role := range []string{"doctor", "receptionist"} {
		if !IsStaffRole(role) {
			t.Errorf("%s harus boleh mengakses antrean staff", role)
		}
	}
	for _, role := range []string{"patient", "admin", "", "unknown"} {
		if IsStaffRole(role) {
			t.Errorf("%q bukan staff", role)
		}
	}
}

func TestAppointmentCreatedEventJSONContract(t *testing.T) {
	raw, err := json.Marshal(model.AppointmentCreatedEvent{
		AppointmentID:   98,
		PatientID:       21,
		ScheduleID:      12,
		AppointmentDate: "2025-01-20",
		QueueNumber:     7,
		Status:          model.AppointmentBooked,
	})
	if err != nil {
		t.Fatalf("marshal event: %v", err)
	}

	got := string(raw)
	want := `{"appointmentId":98,"patientId":21,"scheduleId":12,"appointmentDate":"2025-01-20","queueNumber":7,"status":"booked"}`
	if got != want {
		t.Fatalf("payload = %s, want %s", got, want)
	}
}
