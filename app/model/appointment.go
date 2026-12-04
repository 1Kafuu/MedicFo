package model

import "time"

const (
	AppointmentBooked    = "booked"
	AppointmentCheckedIn = "checked_in"
	AppointmentCompleted = "completed"
	AppointmentCancelled = "cancelled"
)

// AppointmentCreatedEventType adalah jenis event outbox saat antrean dibuat.
const AppointmentCreatedEventType = "appointment.created"

// Appointment adalah baris pada table appointments.
type Appointment struct {
	ID              int64     `json:"id"`
	PatientID       int64     `json:"patientId"`
	ScheduleID      int64     `json:"scheduleId"`
	AppointmentDate string    `json:"appointmentDate"`
	QueueNumber     int       `json:"queueNumber"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"createdAt"`
}

// CreateAppointmentRequest: body POST /appointments.
type CreateAppointmentRequest struct {
	ScheduleID      int64  `json:"scheduleId"`
	AppointmentDate string `json:"appointmentDate"`
}

// UpdateAppointmentStatusRequest: body PATCH /appointments/:id/status.
type UpdateAppointmentStatusRequest struct {
	Status string `json:"status"`
}

// AppointmentCreatedEvent adalah payload event appointment.created pada outbox.
type AppointmentCreatedEvent struct {
	AppointmentID   int64  `json:"appointment_id"`
	UserID          int64  `json:"user_id"`
	ScheduleID      int64  `json:"schedule_id,omitempty"`
	AppointmentDate string `json:"appointment_date"`
	QueueNumber     int    `json:"queue_number"`
	PatientName     string `json:"patient_name"`
	DoctorName      string `json:"doctor_name"`
}
