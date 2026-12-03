package service_test

import (
	"context"
	"net/http"
	"testing"

	"medicfo/app/model"
)

const validMedicalRecordJSON = `{
	"appointmentId": 100,
	"patientId": 10,
	"diagnosis": "Hypertension",
	"symptoms": ["Headache", "headache", "Dizziness"],
	"vitalSigns": {"bloodPressure": "140/90", "temp": 36.8, "heartRate": 88},
	"prescriptions": [{"medicineName": "Amlodipine", "dosage": "1x10mg", "notes": "after meal"}],
	"labResults": [{"testName": "CBC", "result": "Normal", "fileUrl": "https://example.com/cbc.pdf"}]
}`

func TestMedicalRecord_CreateAndReadOwnership(t *testing.T) {
	env := newTestAppEnv(t)
	doctor1 := model.User{ID: 2, Username: "dr_sinta", Role: "doctor"}
	patient10 := model.User{ID: 10, Username: "patient_ani", Role: "patient"}
	patient11 := model.User{ID: 11, Username: "patient_doni", Role: "patient"}
	recep := model.User{ID: 4, Username: "recep1", Role: "receptionist"}

	status, body := env.do(t, &doctor1, http.MethodPost, "/api/v1/medical-records", validMedicalRecordJSON)
	if status != http.StatusCreated {
		t.Fatalf("create status = %d, want 201, body=%v", status, body)
	}
	data := body["data"].(map[string]any)
	recordID := data["id"].(string)
	if data["doctorName"] != "dr. Sinta" {
		t.Errorf("doctorName = %v, want dr. Sinta", data["doctorName"])
	}

	// Duplicate for same appointment must fail with 409
	status, body = env.do(t, &doctor1, http.MethodPost, "/api/v1/medical-records", validMedicalRecordJSON)
	if status != http.StatusConflict || errorCode(body) != "DUPLICATE_MEDICAL_RECORD" {
		t.Fatalf("duplicate status=%d code=%s, want 409 DUPLICATE_MEDICAL_RECORD", status, errorCode(body))
	}

	// Owner patient can read detail, history, and by appointment
	for _, path := range []string{
		"/api/v1/medical-records/" + recordID,
		"/api/v1/medical-records/patient/10",
		"/api/v1/medical-records/appointment/100",
		"/api/v1/medical-records/mine",
	} {
		s, _ := env.do(t, &patient10, http.MethodGet, path, "")
		if s != http.StatusOK {
			t.Errorf("owner patient GET %s = %d, want 200", path, s)
		}
	}

	// Other patient must get 403 FORBIDDEN
	for _, path := range []string{
		"/api/v1/medical-records/" + recordID,
		"/api/v1/medical-records/patient/10",
		"/api/v1/medical-records/appointment/100",
	} {
		s, b := env.do(t, &patient11, http.MethodGet, path, "")
		if s != http.StatusForbidden || errorCode(b) != "FORBIDDEN" {
			t.Errorf("other patient GET %s = %d %s, want 403 FORBIDDEN", path, s, errorCode(b))
		}
	}

	// Receptionist cannot read medical records
	s, _ := env.do(t, &recep, http.MethodGet, "/api/v1/medical-records/"+recordID, "")
	if s != http.StatusForbidden {
		t.Errorf("receptionist GET record = %d, want 403", s)
	}
}

func TestMedicalRecord_DoctorAuthorityAndValidation(t *testing.T) {
	env := newTestAppEnv(t)
	doctor1 := model.User{ID: 2, Username: "dr_sinta", Role: "doctor"}
	doctor2 := model.User{ID: 3, Username: "dr_budi", Role: "doctor"}
	patient10 := model.User{ID: 10, Username: "patient_ani", Role: "patient"}

	// Patient cannot create medical record
	s, _ := env.do(t, &patient10, http.MethodPost, "/api/v1/medical-records", validMedicalRecordJSON)
	if s != http.StatusForbidden {
		t.Errorf("patient create status = %d, want 403", s)
	}

	// Doctor 1 cannot create medical record for Doctor 2's appointment (102)
	otherDoctorPayload := `{
		"appointmentId": 102,
		"patientId": 10,
		"diagnosis": "Flu",
		"symptoms": ["cough"],
		"vitalSigns": {"bloodPressure": "120/80", "temp": 37.5, "heartRate": 80}
	}`
	s, b := env.do(t, &doctor1, http.MethodPost, "/api/v1/medical-records", otherDoctorPayload)
	if s != http.StatusForbidden || errorCode(b) != "FORBIDDEN" {
		t.Errorf("wrong doctor create = %d %s, want 403 FORBIDDEN", s, errorCode(b))
	}

	// Booked appointment (103) cannot have medical record yet
	bookedPayload := `{
		"appointmentId": 103,
		"patientId": 10,
		"diagnosis": "Flu",
		"symptoms": ["cough"],
		"vitalSigns": {"bloodPressure": "120/80", "temp": 37.5, "heartRate": 80}
	}`
	s, b = env.do(t, &doctor1, http.MethodPost, "/api/v1/medical-records", bookedPayload)
	if s != http.StatusBadRequest || errorCode(b) != "VALIDATION_ERROR" {
		t.Errorf("booked appointment create = %d %s, want 400 VALIDATION_ERROR", s, errorCode(b))
	}

	// Create valid record by doctor1, then doctor2 tries to update it -> 403
	s, b = env.do(t, &doctor1, http.MethodPost, "/api/v1/medical-records", validMedicalRecordJSON)
	if s != http.StatusCreated {
		t.Fatalf("create failed: %d %v", s, b)
	}
	recordID := b["data"].(map[string]any)["id"].(string)

	s, b = env.do(t, &doctor2, http.MethodPatch, "/api/v1/medical-records/"+recordID, `{"diagnosis":"Updated"}`)
	if s != http.StatusForbidden || errorCode(b) != "FORBIDDEN" {
		t.Errorf("other doctor update = %d %s, want 403 FORBIDDEN", s, errorCode(b))
	}

	// Owner doctor updates successfully -> 200
	s, b = env.do(t, &doctor1, http.MethodPatch, "/api/v1/medical-records/"+recordID, `{"diagnosis":"Controlled Hypertension"}`)
	if s != http.StatusOK {
		t.Errorf("owner doctor update = %d %v, want 200", s, b)
	}
}

func TestMedicalRecord_NotFoundAndMongoConnectionError(t *testing.T) {
	env := newTestAppEnv(t)
	doctor1 := model.User{ID: 2, Username: "dr_sinta", Role: "doctor"}

	s, b := env.do(t, &doctor1, http.MethodGet, "/api/v1/medical-records/not-valid-id", "")
	if s != http.StatusBadRequest || errorCode(b) != "BAD_REQUEST" {
		t.Errorf("invalid id = %d %s, want 400 BAD_REQUEST", s, errorCode(b))
	}

	s, b = env.do(t, &doctor1, http.MethodGet, "/api/v1/medical-records/670000000000000000000999", "")
	if s != http.StatusNotFound || errorCode(b) != "NOT_FOUND" {
		t.Errorf("missing id = %d %s, want 404 NOT_FOUND", s, errorCode(b))
	}

	env.records.err = context.DeadlineExceeded
	s, b = env.do(t, &doctor1, http.MethodGet, "/api/v1/medical-records/670000000000000000000999", "")
	if s != http.StatusServiceUnavailable || errorCode(b) != "SERVICE_UNAVAILABLE" {
		t.Errorf("mongo timeout = %d %s, want 503 SERVICE_UNAVAILABLE", s, errorCode(b))
	}
}
