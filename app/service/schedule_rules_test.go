package service

import (
	"testing"

	"medicfo/app/model"
)

func TestValidateCreateSchedule(t *testing.T) {
	valid := model.CreateScheduleRequest{
		DoctorID: 1, DayOfWeek: 1, StartTime: "08:00", EndTime: "12:00", Quota: 20,
	}
	if errs := ValidateCreateSchedule(valid); len(errs) != 0 {
		t.Fatalf("valid request rejected: %v", errs)
	}

	invalid := model.CreateScheduleRequest{
		DoctorID: 0, DayOfWeek: 7, StartTime: "12:00", EndTime: "08:00", Quota: 0,
	}
	for _, field := range []string{"doctorId", "dayOfWeek", "endTime", "quota"} {
		if errs := ValidateCreateSchedule(invalid); errs[field] == "" {
			t.Errorf("expected error for %s", field)
		}
	}
}

func TestValidateCreateScheduleRejectsShortTime(t *testing.T) {
	req := model.CreateScheduleRequest{
		DoctorID: 1, DayOfWeek: 1, StartTime: "8:00", EndTime: "12:00", Quota: 10,
	}
	if errs := ValidateCreateSchedule(req); errs["startTime"] == "" {
		t.Fatalf("startTime 8:00 should be rejected: %v", errs)
	}
}

func TestValidateUpdateScheduleRequiresNonNegativeVersion(t *testing.T) {
	req := model.UpdateScheduleRequest{
		DayOfWeek: 1, StartTime: "08:00", EndTime: "12:00", Quota: 10, Version: -1,
	}
	if errs := ValidateUpdateSchedule(req); errs["version"] == "" {
		t.Fatalf("negative version should be rejected: %v", errs)
	}
}
