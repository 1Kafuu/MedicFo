package model

import "time"

// Nama event yang ditulis producer ke tabel outbox.
const EventAppointmentCreated = "appointment.created"

// Nama jenis task dan queue Asynq yang dipakai worker notifikasi.
const (
	TaskAppointmentReminder = "notification:appointment-reminder"
	QueueNotifications      = "notifications"
	AppointmentStatusBooked = "booked"
)

// OutboxEvent adalah satu baris outbox yang belum dipublish.
type OutboxEvent struct {
	ID        int64
	EventType string
	Payload   []byte
	CreatedAt time.Time
}

// AppointmentNotificationEvent adalah payload canonical appointment.created dari booking.
type AppointmentNotificationEvent struct {
	AppointmentID   int64  `json:"appointmentId"`
	PatientID       int64  `json:"patientId"`
	ScheduleID      int64  `json:"scheduleId"`
	AppointmentDate string `json:"appointmentDate"`
	QueueNumber     int    `json:"queueNumber"`
	Status          string `json:"status"`
}

// NotificationJob adalah isi task yang dikirim relay ke Asynq.
// OutboxID adalah idempotency key untuk worker.
type NotificationJob struct {
	OutboxID  int64  `json:"outbox_id"`
	EventType string `json:"event_type"`
	Payload   []byte `json:"payload"`
}

// Message adalah pesan yang akan dikirim mailer.
type Message struct {
	To             string
	Subject        string
	Body           string
	IdempotencyKey string
}

// Notification adalah bukti terkirimnya satu event ke seorang user.
type Notification struct {
	ID       int64      `json:"id"`
	OutboxID int64      `json:"outboxId"`
	UserID   int64      `json:"userId"`
	Channel  string     `json:"channel"`
	Subject  string     `json:"subject"`
	Body     string     `json:"body"`
	SentAt   *time.Time `json:"sentAt,omitempty"`
}
