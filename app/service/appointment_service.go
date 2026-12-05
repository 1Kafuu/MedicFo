package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"medicfo/app/model"
	"medicfo/app/repository"
	"medicfo/helper"
)

type AppointmentService struct {
	tx           *repository.TxManager
	appointments repository.AppointmentRepository
	counters     repository.ScheduleCounterRepository
	outbox       repository.OutboxRepository
	now          func() time.Time
}

func NewAppointmentService(
	tx *repository.TxManager,
	appointments repository.AppointmentRepository,
	counters repository.ScheduleCounterRepository,
	outbox repository.OutboxRepository,
) *AppointmentService {
	return &AppointmentService{
		tx:           tx,
		appointments: appointments,
		counters:     counters,
		outbox:       outbox,
		now:          time.Now,
	}
}

// Create mendaftarkan pasien ke jadwal pada tanggal tertentu.
// Kuota, nomor antrean, antrean, dan event outbox ditulis dalam SATU transaksi.
func (s *AppointmentService) Create(ctx context.Context, patient model.AuthUser, req model.CreateAppointmentRequest) (model.Appointment, error) {
	if !IsPatientRole(patient.Role) {
		return model.Appointment{}, helper.ErrForbidden
	}

	req.AppointmentDate = strings.TrimSpace(req.AppointmentDate)
	if errs := ValidateCreateAppointment(req); len(errs) > 0 {
		return model.Appointment{}, validationError(errs)
	}

	date, _ := ParseAppointmentDate(req.AppointmentDate)
	if IsPastAppointmentDate(date, s.now()) {
		return model.Appointment{}, validationError(map[string]string{
			"appointmentDate": "appointmentDate tidak boleh di masa lalu",
		})
	}

	var created model.Appointment

	err := s.tx.WithTx(ctx, func(tx repository.DBTX) error {
		counters := s.counters.WithTx(tx)
		appointments := s.appointments.WithTx(tx)
		outbox := s.outbox.WithTx(tx)

		schedule, err := counters.LockSchedule(ctx, req.ScheduleID)
		if err != nil {
			return err
		}

		if !DateMatchesWeekday(date, schedule.DayOfWeek) {
			return validationError(map[string]string{
				"appointmentDate": "tanggal tidak sesuai hari praktik jadwal",
			})
		}

		if err := counters.Reserve(ctx, schedule.ID, date, schedule.Quota); err != nil {
			return err
		}

		queueNumber, err := appointments.NextQueueNumber(ctx, schedule.ID, date)
		if err != nil {
			return err
		}

		created, err = appointments.Create(ctx, patient.UserID, schedule.ID, date, queueNumber)
		if err != nil {
			return err
		}

		payload, err := json.Marshal(model.AppointmentCreatedEvent{
			AppointmentID:   created.ID,
			PatientID:       patient.UserID,
			ScheduleID:      created.ScheduleID,
			AppointmentDate: created.AppointmentDate,
			QueueNumber:     created.QueueNumber,
			Status:          model.AppointmentBooked,
		})
		if err != nil {
			return err
		}

		_, err = outbox.Insert(ctx, model.AppointmentCreatedEventType, payload)
		return err
	})

	if err != nil {
		return model.Appointment{}, translateAppointmentError(err)
	}

	return created, nil
}

// Cancel membatalkan antrean milik pasien dan mengembalikan kuotanya.
func (s *AppointmentService) Cancel(ctx context.Context, patient model.AuthUser, id int64) (model.Appointment, error) {
	if !IsPatientRole(patient.Role) {
		return model.Appointment{}, helper.ErrForbidden
	}

	if id <= 0 {
		return model.Appointment{}, validationError(map[string]string{"id": "id tidak valid"})
	}

	current, err := s.appointments.FindByID(ctx, id)
	if err != nil {
		return model.Appointment{}, translateAppointmentError(err)
	}

	if current.PatientID != patient.UserID {
		return model.Appointment{}, helper.ErrForbidden
	}

	if !CanCancelAppointment(current.Status) {
		return model.Appointment{}, helper.ErrInvalidTransition
	}

	date, err := ParseAppointmentDate(current.AppointmentDate)
	if err != nil {
		return model.Appointment{}, helper.ErrInternal
	}

	var cancelled model.Appointment

	err = s.tx.WithTx(ctx, func(tx repository.DBTX) error {
		counters := s.counters.WithTx(tx)
		appointments := s.appointments.WithTx(tx)

		// Urutan kunci sama dengan Create (counter dulu, baru antrean) agar tidak deadlock.
		if err := counters.Release(ctx, current.ScheduleID, date); err != nil {
			return err
		}

		updated, err := appointments.TransitionStatus(
			ctx,
			id,
			model.AppointmentBooked,
			model.AppointmentCancelled,
			nil,
		)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return helper.ErrInvalidTransition
			}
			return err
		}

		cancelled = updated
		return nil
	})

	if err != nil {
		return model.Appointment{}, translateAppointmentError(err)
	}

	return cancelled, nil
}

// ListMine mengembalikan antrean milik pasien yang sedang login.
func (s *AppointmentService) ListMine(ctx context.Context, patient model.AuthUser) ([]model.Appointment, error) {
	if !IsPatientRole(patient.Role) {
		return nil, helper.ErrForbidden
	}

	items, err := s.appointments.ListByPatient(ctx, patient.UserID)
	if err != nil {
		return nil, helper.ErrInternal
	}

	return items, nil
}

// ListBySchedule mengembalikan antrean untuk dokter dan resepsionis.
// Minimal salah satu filter (scheduleID atau date) wajib diisi.
func (s *AppointmentService) ListBySchedule(ctx context.Context, actor model.AuthUser, scheduleID *int64, date string) ([]model.Appointment, error) {
	if !IsStaffRole(actor.Role) {
		return nil, helper.ErrForbidden
	}

	errs := make(map[string]string)

	if scheduleID != nil && *scheduleID <= 0 {
		errs["schedule_id"] = "schedule_id tidak valid"
	}

	var dateFilter *time.Time
	date = strings.TrimSpace(date)

	if date != "" {
		parsed, err := ParseAppointmentDate(date)
		if err != nil {
			errs["date"] = "date harus berformat YYYY-MM-DD"
		} else {
			dateFilter = &parsed
		}
	}

	if scheduleID == nil && date == "" {
		errs["filter"] = "schedule_id atau date wajib diisi"
	}

	if len(errs) > 0 {
		return nil, validationError(errs)
	}

	var doctorUserID *int64
	if actor.Role == "doctor" {
		doctorUserID = &actor.UserID
	}
	items, err := s.appointments.ListBySchedule(ctx, scheduleID, dateFilter, doctorUserID)
	if err != nil {
		return nil, helper.ErrInternal
	}

	return items, nil
}

// UpdateStatus memajukan status antrean: booked -> checked_in -> completed.
func (s *AppointmentService) UpdateStatus(ctx context.Context, actor model.AuthUser, id int64, req model.UpdateAppointmentStatusRequest) (model.Appointment, error) {
	if !IsStaffRole(actor.Role) {
		return model.Appointment{}, helper.ErrForbidden
	}
	if id <= 0 {
		return model.Appointment{}, validationError(map[string]string{"id": "id tidak valid"})
	}

	req.Status = strings.TrimSpace(req.Status)
	if errs := ValidateUpdateAppointmentStatus(req); len(errs) > 0 {
		return model.Appointment{}, validationError(errs)
	}

	var current model.Appointment
	var err error
	if actor.Role == "doctor" {
		current, err = s.appointments.FindByDoctor(ctx, id, actor.UserID)
	} else {
		current, err = s.appointments.FindByID(ctx, id)
	}
	if err != nil {
		return model.Appointment{}, translateAppointmentError(err)
	}

	if !CanTransitionAppointment(current.Status, req.Status) {
		return model.Appointment{}, helper.ErrInvalidTransition
	}

	var doctorUserID *int64
	if actor.Role == "doctor" {
		doctorUserID = &actor.UserID
	}
	updated, err := s.appointments.TransitionStatus(ctx, id, current.Status, req.Status, doctorUserID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.Appointment{}, helper.ErrInvalidTransition
		}
		return model.Appointment{}, translateAppointmentError(err)
	}

	return updated, nil
}

func translateAppointmentError(err error) error {
	var appErr *helper.AppError

	switch {
	case errors.As(err, &appErr):
		return appErr
	case errors.Is(err, repository.ErrForbidden):
		return helper.ErrForbidden
	case errors.Is(err, repository.ErrNotFound):
		return helper.ErrNotFound
	case errors.Is(err, repository.ErrQuotaExceeded):
		return helper.ErrQuotaExceeded
	case errors.Is(err, repository.ErrDuplicate):
		return helper.ErrDuplicateAppointment
	default:
		return helper.ErrInternal
	}
}
