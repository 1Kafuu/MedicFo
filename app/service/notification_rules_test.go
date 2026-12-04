package service

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"medicfo/app/model"
	"medicfo/helper"
)

// TestAppointmentPayloadMatchesProducerContract memastikan worker membaca payload yang ditulis producer booking, termasuk schedule_id.
func TestAppointmentPayloadMatchesProducerContract(t *testing.T) {
	raw := []byte(`{
		"appointment_id": 98,
		"user_id": 21,
		"schedule_id": 5,
		"appointment_date": "2026-11-26",
		"queue_number": 7,
		"patient_name": "Budi",
		"doctor_name": "dr. Sinta"
	}`)

	var event model.AppointmentNotificationEvent
	if err := json.Unmarshal(raw, &event); err != nil {
		t.Fatalf("payload producer harus terbaca: %v", err)
	}
	if event.AppointmentID != 98 || event.UserID != 21 || event.ScheduleID != 5 {
		t.Fatalf("payload tidak terbaca lengkap: %+v", event)
	}
	if _, err := BuildMessage(model.EventAppointmentCreated, event,
		model.User{ID: 21, Email: "budi@mail.com"}); err != nil {
		t.Fatalf("BuildMessage: %v", err)
	}
}

func TestBuildMessage(t *testing.T) {
	event := model.AppointmentNotificationEvent{
		UserID: 21, AppointmentID: 98, AppointmentDate: "2026-11-26",
		QueueNumber: 7, PatientName: "Budi", DoctorName: "dr. Sinta",
	}
	user := model.User{ID: 21, Email: "budi@mail.com"}

	msg, err := BuildMessage(model.EventAppointmentCreated, event, user)
	if err != nil {
		t.Fatalf("BuildMessage: %v", err)
	}
	if msg.To != user.Email {
		t.Errorf("To = %q, ingin %q", msg.To, user.Email)
	}
	if !strings.Contains(msg.Subject, event.AppointmentDate) {
		t.Errorf("Subject tidak memuat tanggal: %q", msg.Subject)
	}
	if !strings.Contains(msg.Body, "dr. Sinta") || !strings.Contains(msg.Body, "7") {
		t.Errorf("Body tidak memuat dokter/nomor antrean: %q", msg.Body)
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
		t.Fatalf("err = %v, ingin ErrPermanentDelivery", err)
	}
}

func TestBuildMessageRejectsIncompleteAppointment(t *testing.T) {
	event := model.AppointmentNotificationEvent{
		UserID: 21, AppointmentID: 98, AppointmentDate: "2026-11-26",
		QueueNumber: 7, PatientName: "Budi",
	}
	_, err := BuildMessage(model.EventAppointmentCreated, event, model.User{ID: 21, Email: "budi@mail.com"})
	if !errors.Is(err, helper.ErrPermanentDelivery) {
		t.Fatalf("err = %v, ingin ErrPermanentDelivery", err)
	}
}

func TestBuildMessageRejectsInvalidAppointmentDate(t *testing.T) {
	event := model.AppointmentNotificationEvent{
		UserID: 21, AppointmentID: 98, AppointmentDate: "next Tuesday",
		QueueNumber: 7, PatientName: "Budi", DoctorName: "dr. Sinta",
	}
	_, err := BuildMessage(model.EventAppointmentCreated, event, model.User{ID: 21, Email: "budi@mail.com"})
	if !errors.Is(err, helper.ErrPermanentDelivery) {
		t.Fatalf("err = %v, ingin ErrPermanentDelivery", err)
	}
}
