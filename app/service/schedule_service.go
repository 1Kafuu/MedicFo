package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"medicfo/app/model"
	"medicfo/app/repository"
	"medicfo/helper"
)

type ScheduleService struct {
	schedules repository.ScheduleRepository
	doctors   repository.DoctorRepository
}

func NewScheduleService(
	schedules repository.ScheduleRepository,
	doctors repository.DoctorRepository,
) *ScheduleService {
	return &ScheduleService{schedules: schedules, doctors: doctors}
}

func (s *ScheduleService) Create(ctx context.Context, req model.CreateScheduleRequest) (model.Schedule, error) {
	req.StartTime = strings.TrimSpace(req.StartTime)
	req.EndTime = strings.TrimSpace(req.EndTime)
	if errs := ValidateCreateSchedule(req); len(errs) > 0 {
		return model.Schedule{}, validationError(errs)
	}

	if _, err := s.doctors.FindByID(ctx, req.DoctorID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.Schedule{}, validationError(map[string]string{
				"doctorId": "doctor tidak ditemukan",
			})
		}
		return model.Schedule{}, helper.ErrInternal
	}

	created, err := s.schedules.Create(ctx, model.Schedule{
		DoctorID:  req.DoctorID,
		DayOfWeek: req.DayOfWeek,
		StartTime: req.StartTime,
		EndTime:   req.EndTime,
		Quota:     req.Quota,
	})
	if err != nil {
		return model.Schedule{}, translateScheduleError(err)
	}
	return created, nil
}

func (s *ScheduleService) Get(ctx context.Context, id int64) (model.Schedule, error) {
	if id <= 0 {
		return model.Schedule{}, validationError(map[string]string{"id": "id tidak valid"})
	}
	schedule, err := s.schedules.FindByID(ctx, id)
	if err != nil {
		return model.Schedule{}, translateScheduleError(err)
	}
	return schedule, nil
}

func (s *ScheduleService) List(ctx context.Context, doctorID *int64, date string) ([]model.Schedule, error) {
	if doctorID != nil && *doctorID <= 0 {
		return nil, validationError(map[string]string{"doctor_id": "doctor_id tidak valid"})
	}

	var dayOfWeek *int
	date = strings.TrimSpace(date)
	if date != "" {
		parsed, err := time.ParseInLocation("2006-01-02", date, time.UTC)
		if err != nil {
			return nil, validationError(map[string]string{
				"date": "date harus berformat YYYY-MM-DD",
			})
		}
		weekday := int(parsed.Weekday())
		dayOfWeek = &weekday
	}

	items, err := s.schedules.List(ctx, doctorID, dayOfWeek)
	if err != nil {
		return nil, helper.ErrInternal
	}
	return items, nil
}

func (s *ScheduleService) Update(ctx context.Context, id int64, req model.UpdateScheduleRequest) (model.Schedule, error) {
	if id <= 0 {
		return model.Schedule{}, validationError(map[string]string{"id": "id tidak valid"})
	}
	req.StartTime = strings.TrimSpace(req.StartTime)
	req.EndTime = strings.TrimSpace(req.EndTime)
	if errs := ValidateUpdateSchedule(req); len(errs) > 0 {
		return model.Schedule{}, validationError(errs)
	}

	updated, err := s.schedules.Update(ctx, id, req)
	if err != nil {
		return model.Schedule{}, translateScheduleError(err)
	}
	return updated, nil
}

func translateScheduleError(err error) error {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return helper.ErrNotFound
	case errors.Is(err, repository.ErrVersionConflict):
		return helper.ErrVersionConflict
	case errors.Is(err, repository.ErrQuotaExceeded):
		return helper.ErrQuotaExceeded
	default:
		return helper.ErrInternal
	}
}
