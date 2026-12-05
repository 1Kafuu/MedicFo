package service

import (
	"errors"
	"strings"
	"time"

	"medicfo/app/model"
)

func ValidateCreateSchedule(req model.CreateScheduleRequest) map[string]string {
	errs := make(map[string]string)
	if req.DoctorID <= 0 {
		errs["doctorId"] = "doctorId wajib diisi"
	}
	if req.DayOfWeek < 0 || req.DayOfWeek > 6 {
		errs["dayOfWeek"] = "dayOfWeek harus 0-6"
	}
	validateScheduleTime(req.StartTime, req.EndTime, errs)
	if req.Quota <= 0 {
		errs["quota"] = "quota harus lebih besar dari 0"
	}
	return errs
}

func ValidateUpdateSchedule(req model.UpdateScheduleRequest) map[string]string {
	errs := make(map[string]string)
	if req.Version < 0 {
		errs["version"] = "version tidak valid"
	}
	if req.DayOfWeek < 0 || req.DayOfWeek > 6 {
		errs["dayOfWeek"] = "dayOfWeek harus 0-6"
	}
	validateScheduleTime(req.StartTime, req.EndTime, errs)
	if req.Quota <= 0 {
		errs["quota"] = "quota harus lebih besar dari 0"
	}
	return errs
}

func validateScheduleTime(start, end string, errs map[string]string) {
	start = strings.TrimSpace(start)
	end = strings.TrimSpace(end)
	startAt, startErr := parseScheduleTime(start)
	endAt, endErr := parseScheduleTime(end)
	if startErr != nil {
		errs["startTime"] = "startTime harus berformat HH:MM"
	}
	if endErr != nil {
		errs["endTime"] = "endTime harus berformat HH:MM"
	}
	if startErr == nil && endErr == nil && !endAt.After(startAt) {
		errs["endTime"] = "endTime harus setelah startTime"
	}
}

func parseScheduleTime(value string) (time.Time, error) {
	if len(value) != 5 ||
		value[2] != ':' ||
		value[0] < '0' || value[0] > '9' ||
		value[1] < '0' || value[1] > '9' ||
		value[3] < '0' || value[3] > '9' ||
		value[4] < '0' || value[4] > '9' {
		return time.Time{}, errors.New("format harus HH:MM")
	}

	return time.Parse("15:04", value)
}
