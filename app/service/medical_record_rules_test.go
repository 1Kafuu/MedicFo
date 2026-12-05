package service

import (
	"slices"
	"strings"
	"testing"

	"medicfo/app/model"
)

func TestNormalizeMedicalRecordLimit(t *testing.T) {
	cases := map[int]int{-1: 10, 0: 10, 5: 5, 50: 50, 120: 50}
	for in, want := range cases {
		if got := NormalizeMedicalRecordLimit(in); got != want {
			t.Errorf("NormalizeMedicalRecordLimit(%d) = %d, want %d", in, got, want)
		}
	}
}

func TestNormalizeStringList(t *testing.T) {
	tests := []struct {
		name      string
		in        []string
		lowercase bool
		want      []string
	}{
		{name: "trim and dedup preserving first case", in: []string{" Fever ", "Headache", "fever", "  "}, lowercase: false, want: []string{"Fever", "Headache"}},
		{name: "lowercase mode", in: []string{" Ramah ", "TELITI", "ramah"}, lowercase: true, want: []string{"ramah", "teliti"}},
		{name: "nil input returns empty slice", in: nil, lowercase: true, want: []string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NormalizeStringList(tt.in, tt.lowercase)
			if got == nil {
				t.Fatal("NormalizeStringList returned nil slice")
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestValidateCreateMedicalRecord(t *testing.T) {
	valid := model.CreateMedicalRecordRequest{
		AppointmentID: 10,
		PatientID:     20,
		Diagnosis:     "Hypertension",
		Symptoms:      []string{"headache", "dizziness"},
		VitalSigns:    model.VitalSigns{BloodPressure: "130/85", Temp: 36.7, HeartRate: 80},
		Prescriptions: []model.Prescription{{MedicineName: "Amlodipine", Dosage: "1x5mg", Notes: "after meal"}},
		LabResults:    []model.LabResult{{TestName: "CBC", Result: "Normal", FileURL: "https://example.com/cbc.pdf"}},
	}

	if errs := ValidateCreateMedicalRecord(valid); len(errs) != 0 {
		t.Fatalf("valid payload rejected: %v", errs)
	}

	invalid := model.CreateMedicalRecordRequest{
		AppointmentID: 0,
		PatientID:     -1,
		Diagnosis:     "A",
		VitalSigns:    model.VitalSigns{BloodPressure: "80/120", Temp: 28.0, HeartRate: 300},
		Prescriptions: []model.Prescription{{MedicineName: "", Dosage: ""}},
		LabResults:    []model.LabResult{{TestName: "", Result: "", FileURL: "ftp://bad.url"}},
	}
	errs := ValidateCreateMedicalRecord(invalid)
	for _, key := range []string{
		"appointmentId",
		"patientId",
		"diagnosis",
		"vitalSigns.bloodPressure",
		"vitalSigns.temp",
		"vitalSigns.heartRate",
		"prescriptions[0].medicineName",
		"prescriptions[0].dosage",
		"labResults[0].testName",
		"labResults[0].result",
		"labResults[0].fileUrl",
	} {
		if errs[key] == "" {
			t.Errorf("expected validation error for %s", key)
		}
	}

	tooLong := valid
	tooLong.Diagnosis = strings.Repeat("x", 501)
	if errs := ValidateCreateMedicalRecord(tooLong); errs["diagnosis"] == "" {
		t.Error("expected validation error for diagnosis > 500 chars")
	}
}

func TestValidateUpdateMedicalRecord(t *testing.T) {
	if errs := ValidateUpdateMedicalRecord(model.UpdateMedicalRecordRequest{}); errs["body"] == "" {
		t.Fatal("empty update body should be rejected")
	}

	diag := "Acute Bronchitis"
	if errs := ValidateUpdateMedicalRecord(model.UpdateMedicalRecordRequest{Diagnosis: &diag}); len(errs) != 0 {
		t.Fatalf("valid partial update rejected: %v", errs)
	}

	badVS := model.VitalSigns{BloodPressure: "invalid", Temp: 37.0, HeartRate: 75}
	if errs := ValidateUpdateMedicalRecord(model.UpdateMedicalRecordRequest{VitalSigns: &badVS}); errs["vitalSigns.bloodPressure"] == "" {
		t.Error("invalid bloodPressure should be rejected")
	}
}
