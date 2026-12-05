package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"medicfo/app/model"
	"medicfo/helper"
)

var errUnknownEvent = errors.New("unknown event type")

// BuildMessage menyusun pesan dari canonical event. Nama pasien/dokter tidak dibawa event.
func BuildMessage(eventType string, e model.AppointmentNotificationEvent, user model.User) (model.Message, error) {
	if eventType != model.EventAppointmentCreated {
		return model.Message{}, fmt.Errorf("%w: %q", errUnknownEvent, eventType)
	}
	appointmentDate := strings.TrimSpace(e.AppointmentDate)
	if e.PatientID <= 0 || e.AppointmentID <= 0 || e.ScheduleID <= 0 || e.QueueNumber <= 0 ||
		e.Status != model.AppointmentStatusBooked || appointmentDate == "" {
		return model.Message{}, fmt.Errorf("%w: data appointment tidak lengkap", helper.ErrPermanentDelivery)
	}
	if _, err := time.Parse("2006-01-02", appointmentDate); err != nil {
		return model.Message{}, fmt.Errorf("%w: tanggal appointment tidak valid", helper.ErrPermanentDelivery)
	}
	if user.Email == "" {
		return model.Message{}, fmt.Errorf("%w: user %d tidak punya email", helper.ErrPermanentDelivery, user.ID)
	}

	return model.Message{
		To:      user.Email,
		Subject: fmt.Sprintf("Pengingat antrean %s", appointmentDate),
		Body: fmt.Sprintf(
			"Anda memiliki antrean pada tanggal %s. Nomor antrean Anda adalah %d.",
			appointmentDate, e.QueueNumber,
		),
	}, nil
}
