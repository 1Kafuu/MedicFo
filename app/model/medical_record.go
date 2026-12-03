package model

import "time"

type VitalSigns struct {
	BloodPressure string  `json:"bloodPressure"`
	Temp          float64 `json:"temp"`
	HeartRate     int     `json:"heartRate"`
}

type Prescription struct {
	MedicineName string `json:"medicineName"`
	Dosage       string `json:"dosage"`
	Notes        string `json:"notes"`
}

type LabResult struct {
	TestName string `json:"testName"`
	Result   string `json:"result"`
	FileURL  string `json:"fileUrl"`
}

type MedicalRecord struct {
	ID            string         `json:"id"`
	AppointmentID int64          `json:"appointmentId"`
	PatientID     int64          `json:"patientId"`
	DoctorID      int64          `json:"doctorId"`
	DoctorName    string         `json:"doctorName"`
	Diagnosis     string         `json:"diagnosis"`
	Symptoms      []string       `json:"symptoms"`
	VitalSigns    VitalSigns     `json:"vitalSigns"`
	Prescriptions []Prescription `json:"prescriptions"`
	LabResults    []LabResult    `json:"labResults"`
	CreatedAt     time.Time      `json:"createdAt"`
}

type CreateMedicalRecordRequest struct {
	AppointmentID int64          `json:"appointmentId"`
	PatientID     int64          `json:"patientId"`
	Diagnosis     string         `json:"diagnosis"`
	Symptoms      []string       `json:"symptoms"`
	VitalSigns    VitalSigns     `json:"vitalSigns"`
	Prescriptions []Prescription `json:"prescriptions"`
	LabResults    []LabResult    `json:"labResults"`
}

type UpdateMedicalRecordRequest struct {
	Diagnosis     *string         `json:"diagnosis,omitempty"`
	Symptoms      *[]string       `json:"symptoms,omitempty"`
	VitalSigns    *VitalSigns     `json:"vitalSigns,omitempty"`
	Prescriptions *[]Prescription `json:"prescriptions,omitempty"`
	LabResults    *[]LabResult    `json:"labResults,omitempty"`
}

type MedicalRecordPage struct {
	Items      []MedicalRecord `json:"items"`
	NextCursor string          `json:"nextCursor,omitempty"`
	HasMore    bool            `json:"hasMore"`
}
