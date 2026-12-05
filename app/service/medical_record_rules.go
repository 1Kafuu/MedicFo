package service

import (
	"fmt"
	"strconv"
	"strings"

	"medicfo/app/model"
)

const (
	defaultMedicalRecordLimit = 10
	maxMedicalRecordLimit     = 50
)

func NormalizeMedicalRecordLimit(limit int) int {
	switch {
	case limit <= 0:
		return defaultMedicalRecordLimit
	case limit > maxMedicalRecordLimit:
		return maxMedicalRecordLimit
	}
	return limit
}

// NormalizeStringList merapikan array string (trimmed, lowercase opsional, tanpa duplikat dan kosong).
func NormalizeStringList(items []string, lowercase bool) []string {
	result := make([]string, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		v := strings.TrimSpace(item)
		if lowercase {
			v = strings.ToLower(v)
		}
		if v == "" {
			continue
		}
		key := strings.ToLower(v)
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, v)
	}
	return result
}

func NormalizeCreateMedicalRecord(req model.CreateMedicalRecordRequest) model.CreateMedicalRecordRequest {
	req.Diagnosis = strings.TrimSpace(req.Diagnosis)
	req.Symptoms = NormalizeStringList(req.Symptoms, false)
	req.VitalSigns.BloodPressure = strings.TrimSpace(req.VitalSigns.BloodPressure)
	req.Prescriptions = normalizePrescriptions(req.Prescriptions)
	req.LabResults = normalizeLabResults(req.LabResults)
	return req
}

func NormalizeUpdateMedicalRecord(req model.UpdateMedicalRecordRequest) model.UpdateMedicalRecordRequest {
	if req.Diagnosis != nil {
		v := strings.TrimSpace(*req.Diagnosis)
		req.Diagnosis = &v
	}
	if req.Symptoms != nil {
		v := NormalizeStringList(*req.Symptoms, false)
		req.Symptoms = &v
	}
	if req.VitalSigns != nil {
		vs := *req.VitalSigns
		vs.BloodPressure = strings.TrimSpace(vs.BloodPressure)
		req.VitalSigns = &vs
	}
	if req.Prescriptions != nil {
		v := normalizePrescriptions(*req.Prescriptions)
		req.Prescriptions = &v
	}
	if req.LabResults != nil {
		v := normalizeLabResults(*req.LabResults)
		req.LabResults = &v
	}
	return req
}

func normalizePrescriptions(items []model.Prescription) []model.Prescription {
	out := make([]model.Prescription, 0, len(items))
	for _, item := range items {
		out = append(out, model.Prescription{
			MedicineName: strings.TrimSpace(item.MedicineName),
			Dosage:       strings.TrimSpace(item.Dosage),
			Notes:        strings.TrimSpace(item.Notes),
		})
	}
	return out
}

func normalizeLabResults(items []model.LabResult) []model.LabResult {
	out := make([]model.LabResult, 0, len(items))
	for _, item := range items {
		out = append(out, model.LabResult{
			TestName: strings.TrimSpace(item.TestName),
			Result:   strings.TrimSpace(item.Result),
			FileURL:  strings.TrimSpace(item.FileURL),
		})
	}
	return out
}

func ValidateCreateMedicalRecord(req model.CreateMedicalRecordRequest) map[string]string {
	errs := make(map[string]string)

	if req.AppointmentID <= 0 {
		errs["appointmentId"] = "appointmentId wajib diisi"
	}
	if req.PatientID <= 0 {
		errs["patientId"] = "patientId wajib diisi"
	}
	if msg := checkDiagnosis(req.Diagnosis); msg != "" {
		errs["diagnosis"] = msg
	}
	if len(req.Symptoms) > 30 {
		errs["symptoms"] = "symptoms maksimal 30 item"
	}
	validateVitalSigns(req.VitalSigns, errs)
	validatePrescriptions(req.Prescriptions, errs)
	validateLabResults(req.LabResults, errs)

	return errs
}

func ValidateUpdateMedicalRecord(req model.UpdateMedicalRecordRequest) map[string]string {
	errs := make(map[string]string)

	if req.Diagnosis == nil && req.Symptoms == nil && req.VitalSigns == nil &&
		req.Prescriptions == nil && req.LabResults == nil {
		errs["body"] = "minimal satu field harus diisi"
		return errs
	}
	if req.Diagnosis != nil {
		if msg := checkDiagnosis(*req.Diagnosis); msg != "" {
			errs["diagnosis"] = msg
		}
	}
	if req.Symptoms != nil && len(*req.Symptoms) > 30 {
		errs["symptoms"] = "symptoms maksimal 30 item"
	}
	if req.VitalSigns != nil {
		validateVitalSigns(*req.VitalSigns, errs)
	}
	if req.Prescriptions != nil {
		validatePrescriptions(*req.Prescriptions, errs)
	}
	if req.LabResults != nil {
		validateLabResults(*req.LabResults, errs)
	}

	return errs
}

func checkDiagnosis(diagnosis string) string {
	d := strings.TrimSpace(diagnosis)
	switch {
	case d == "":
		return "diagnosis wajib diisi"
	case len(d) < 2:
		return "diagnosis minimal 2 karakter"
	case len(d) > 500:
		return "diagnosis maksimal 500 karakter"
	}
	return ""
}

func validateVitalSigns(vs model.VitalSigns, errs map[string]string) {
	if !isValidBloodPressure(vs.BloodPressure) {
		errs["vitalSigns.bloodPressure"] = "bloodPressure harus berformat sistolik/diastolik (mis. 120/80)"
	}
	if vs.Temp < 30.0 || vs.Temp > 45.0 {
		errs["vitalSigns.temp"] = "temp harus antara 30.0 dan 45.0"
	}
	if vs.HeartRate < 20 || vs.HeartRate > 250 {
		errs["vitalSigns.heartRate"] = "heartRate harus antara 20 dan 250"
	}
}

func isValidBloodPressure(bp string) bool {
	parts := strings.Split(strings.TrimSpace(bp), "/")
	if len(parts) != 2 {
		return false
	}
	sys, err1 := strconv.Atoi(parts[0])
	dia, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return false
	}
	return sys >= 40 && sys <= 300 && dia >= 20 && dia <= 200 && sys > dia
}

func validatePrescriptions(items []model.Prescription, errs map[string]string) {
	if len(items) > 50 {
		errs["prescriptions"] = "prescriptions maksimal 50 item"
		return
	}
	for i, item := range items {
		if strings.TrimSpace(item.MedicineName) == "" {
			errs[fmt.Sprintf("prescriptions[%d].medicineName", i)] = "medicineName wajib diisi"
		}
		if strings.TrimSpace(item.Dosage) == "" {
			errs[fmt.Sprintf("prescriptions[%d].dosage", i)] = "dosage wajib diisi"
		}
	}
}

func validateLabResults(items []model.LabResult, errs map[string]string) {
	if len(items) > 50 {
		errs["labResults"] = "labResults maksimal 50 item"
		return
	}
	for i, item := range items {
		if strings.TrimSpace(item.TestName) == "" {
			errs[fmt.Sprintf("labResults[%d].testName", i)] = "testName wajib diisi"
		}
		if strings.TrimSpace(item.Result) == "" {
			errs[fmt.Sprintf("labResults[%d].result", i)] = "result wajib diisi"
		}
		if u := strings.TrimSpace(item.FileURL); u != "" {
			if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
				errs[fmt.Sprintf("labResults[%d].fileUrl", i)] = "fileUrl harus diawali http:// atau https://"
			}
		}
	}
}
