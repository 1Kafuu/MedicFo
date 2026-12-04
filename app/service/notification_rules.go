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

// BuildMessage menyusun pesan dari event. Fungsi murni: tidak menyentuh database, Redis, atau mailer sehingga mudah diuji.
func BuildMessage(eventType string, e model.AppointmentNotificationEvent, user model.User) (model.Message, error) {
	if eventType != model.EventAppointmentCreated {
		return model.Message{}, fmt.Errorf("%w: %q", errUnknownEvent, eventType)
	}
	appointmentDate := strings.TrimSpace(e.AppointmentDate)
	if e.UserID <= 0 || e.AppointmentID <= 0 || e.QueueNumber <= 0 ||
		appointmentDate == "" || strings.TrimSpace(e.PatientName) == "" || strings.TrimSpace(e.DoctorName) == "" {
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
			"Halo %s, Anda memiliki antrean dengan %s pada tanggal %s. Nomor antrean Anda adalah %d.",
			e.PatientName, e.DoctorName, appointmentDate, e.QueueNumber,
		),
	}, nil
}
