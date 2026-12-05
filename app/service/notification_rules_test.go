package service

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"medicfo/app/model"
	"medicfo/helper"
)

func canonicalNotificationEvent() model.AppointmentNotificationEvent {
	return model.AppointmentNotificationEvent{
		AppointmentID:   98,
		PatientID:       21,
		ScheduleID:      5,
		AppointmentDate: "2026-11-26",
		QueueNumber:     7,
		Status:          model.AppointmentStatusBooked,
	}
}

func TestAppointmentPayloadMatchesProducerContract(t *testing.T) {
	raw := []byte(`{
		"appointmentId": 98,
		"patientId": 21,
		"scheduleId": 5,
		"appointmentDate": "2026-11-26",
		"queueNumber": 7,
		"status": "booked"
	}`)

	var event model.AppointmentNotificationEvent
	if err := json.Unmarshal(raw, &event); err != nil {
		t.Fatalf("payload producer harus terbaca: %v", err)
	}
	if event != canonicalNotificationEvent() {
		t.Fatalf("payload = %+v, want %+v", event, canonicalNotificationEvent())
	}
	if _, err := BuildMessage(model.EventAppointmentCreated, event, model.User{ID: 21, Email: "budi@mail.com"}); err != nil {
		t.Fatalf("BuildMessage: %v", err)
	}
}

func TestBuildMessage(t *testing.T) {
	event := canonicalNotificationEvent()
	user := model.User{ID: 21, Email: "budi@mail.com"}

	msg, err := BuildMessage(model.EventAppointmentCreated, event, user)
	if err != nil {
		t.Fatalf("BuildMessage: %v", err)
	}
	if msg.To != user.Email {
		t.Errorf("To = %q, want %q", msg.To, user.Email)
	}
	if !strings.Contains(msg.Subject, event.AppointmentDate) {
		t.Errorf("Subject tidak memuat tanggal: %q", msg.Subject)
	}
	if !strings.Contains(msg.Body, "7") {
		t.Errorf("Body tidak memuat nomor antrean: %q", msg.Body)
	}
}

func TestBuildMessageUnknownEvent(t *testing.T) {
	if _, err := BuildMessage("unknown.event", model.AppointmentNotificationEvent{}, model.User{Email: "a@b.c"}); err == nil {
		t.Fatal("event tidak dikenal seharusnya menghasilkan error")
	}
}

func TestBuildMessageMissingEmailIsPermanent(t *testing.T) {
	_, err := BuildMessage(model.EventAppointmentCreated, model.AppointmentNotificationEvent{}, model.User{ID: 1})
	if !errors.Is(err, helper.ErrPermanentDelivery) {
		t.Fatalf("err = %v, want ErrPermanentDelivery", err)
	}
}

func TestBuildMessageRejectsIncompleteAppointment(t *testing.T) {
	event := canonicalNotificationEvent()
	event.ScheduleID = 0
	_, err := BuildMessage(model.EventAppointmentCreated, event, model.User{ID: 21, Email: "budi@mail.com"})
	if !errors.Is(err, helper.ErrPermanentDelivery) {
		t.Fatalf("err = %v, want ErrPermanentDelivery", err)
	}
}

func TestBuildMessageRejectsInvalidAppointmentDate(t *testing.T) {
	event := canonicalNotificationEvent()
	event.AppointmentDate = "next Tuesday"
	_, err := BuildMessage(model.EventAppointmentCreated, event, model.User{ID: 21, Email: "budi@mail.com"})
	if !errors.Is(err, helper.ErrPermanentDelivery) {
		t.Fatalf("err = %v, want ErrPermanentDelivery", err)
	}
}
