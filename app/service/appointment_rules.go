package service

import (
	"strings"
	"time"

	"medicfo/app/model"
)

const appointmentDateLayout = "2006-01-02"

// Tanggal "hari ini" mengikuti WIB agar booking pagi hari tidak dianggap kemarin.
var appointmentZone = time.FixedZone("WIB", 7*60*60)

// ParseAppointmentDate membaca tanggal berformat YYYY-MM-DD.
func ParseAppointmentDate(raw string) (time.Time, error) {
	return time.ParseInLocation(appointmentDateLayout, strings.TrimSpace(raw), time.UTC)
}

// IsPastAppointmentDate: true bila date sebelum hari ini (WIB).
func IsPastAppointmentDate(date, now time.Time) bool {
	local := now.In(appointmentZone)
	today := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
	return date.Before(today)
}

// DateMatchesWeekday: true bila date jatuh pada hari praktik (0=Minggu ... 6=Sabtu).
func DateMatchesWeekday(date time.Time, dayOfWeek int) bool {
	return int(date.Weekday()) == dayOfWeek
}

// CanCancelAppointment: pasien hanya boleh membatalkan antrean berstatus booked.
func CanCancelAppointment(status string) bool {
	return status == model.AppointmentBooked
}

// CanTransitionAppointment: alur petugas booked -> checked_in -> completed.
func CanTransitionAppointment(from, to string) bool {
	switch from {
	case model.AppointmentBooked:
		return to == model.AppointmentCheckedIn
	case model.AppointmentCheckedIn:
		return to == model.AppointmentCompleted
	}
	return false
}

// IsPatientRole adalah satu-satunya role yang boleh membuat dan membatalkan appointment.
func IsPatientRole(role string) bool {
	return role == "patient"
}

// IsStaffRole: peran yang boleh melihat antrean semua pasien.
func IsStaffRole(role string) bool {
	return role == "doctor" || role == "receptionist"
}

// ValidateCreateAppointment memeriksa DTO pembuatan antrean.
func ValidateCreateAppointment(req model.CreateAppointmentRequest) map[string]string {
	errs := make(map[string]string)

	if req.ScheduleID <= 0 {
		errs["scheduleId"] = "scheduleId wajib diisi"
	}
	if strings.TrimSpace(req.AppointmentDate) == "" {
		errs["appointmentDate"] = "appointmentDate wajib diisi"
	} else if _, err := ParseAppointmentDate(req.AppointmentDate); err != nil {
		errs["appointmentDate"] = "appointmentDate harus berformat YYYY-MM-DD"
	}
	return errs
}

// ValidateUpdateAppointmentStatus memeriksa status tujuan yang dikirim petugas.
func ValidateUpdateAppointmentStatus(req model.UpdateAppointmentStatusRequest) map[string]string {
	errs := make(map[string]string)

	switch strings.TrimSpace(req.Status) {
	case model.AppointmentCheckedIn, model.AppointmentCompleted:
	default:
		errs["status"] = "status harus checked_in atau completed"
	}
	return errs
}
