package service

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"medicfo/app/model"
	"medicfo/app/repository"
	"medicfo/helper"
)

type MedicalRecordService struct {
	records      repository.MedicalRecordRepository
	doctors      repository.DoctorRepository
	users        repository.UserRepository
	appointments repository.AppointmentLookupRepository
	perms        *helper.PermissionSet
}

func NewMedicalRecordService(
	records repository.MedicalRecordRepository,
	doctors repository.DoctorRepository,
	users repository.UserRepository,
	appointments repository.AppointmentLookupRepository,
	perms *helper.PermissionSet,
) *MedicalRecordService {
	return &MedicalRecordService{
		records:      records,
		doctors:      doctors,
		users:        users,
		appointments: appointments,
		perms:        perms,
	}
}

func (s *MedicalRecordService) Create(ctx context.Context, authUser model.AuthUser, req model.CreateMedicalRecordRequest) (model.MedicalRecord, error) {
	req = NormalizeCreateMedicalRecord(req)
	if errs := ValidateCreateMedicalRecord(req); len(errs) > 0 {
		return model.MedicalRecord{}, validationError(errs)
	}

	doctor, err := s.doctors.FindByUserID(ctx, authUser.UserID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.MedicalRecord{}, &helper.AppError{
				Code:   "FORBIDDEN",
				Status: http.StatusForbidden,
				Detail: "user does not have a doctor profile",
			}
		}
		return model.MedicalRecord{}, helper.ErrInternal
	}

	patient, err := s.users.FindByID(ctx, req.PatientID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.MedicalRecord{}, validationError(map[string]string{
				"patientId": "pasien tidak ditemukan",
			})
		}
		return model.MedicalRecord{}, helper.ErrInternal
	}
	if patient.Role != "patient" {
		return model.MedicalRecord{}, validationError(map[string]string{
			"patientId": "user bukan ber-role patient",
		})
	}

	appt, err := s.appointments.FindByID(ctx, req.AppointmentID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.MedicalRecord{}, helper.ErrNotFound
		}
		if errors.Is(err, repository.ErrDependencyUnavailable) {
			return model.MedicalRecord{}, helper.ErrServiceUnavailable
		}
		return model.MedicalRecord{}, helper.ErrInternal
	}
	if appt.PatientID != req.PatientID {
		return model.MedicalRecord{}, validationError(map[string]string{
			"patientId": "patientId tidak sesuai dengan appointment",
		})
	}
	if appt.DoctorID != doctor.ID {
		return model.MedicalRecord{}, &helper.AppError{
			Code:   "FORBIDDEN",
			Status: http.StatusForbidden,
			Detail: "you can only manage medical records for your own appointments",
		}
	}
	if appt.Status != "checked_in" && appt.Status != "completed" {
		return model.MedicalRecord{}, validationError(map[string]string{
			"appointmentId": "appointment harus berstatus checked_in atau completed",
		})
	}

	created, err := s.records.Create(ctx, model.MedicalRecord{
		AppointmentID: req.AppointmentID,
		PatientID:     req.PatientID,
		DoctorID:      doctor.ID,
		DoctorName:    doctor.Name,
		Diagnosis:     req.Diagnosis,
		Symptoms:      req.Symptoms,
		VitalSigns:    req.VitalSigns,
		Prescriptions: req.Prescriptions,
		LabResults:    req.LabResults,
	})
	if err != nil {
		return model.MedicalRecord{}, translateMedicalRecordError(err)
	}
	return created, nil
}

func (s *MedicalRecordService) Update(ctx context.Context, authUser model.AuthUser, id string, req model.UpdateMedicalRecordRequest) (model.MedicalRecord, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return model.MedicalRecord{}, helper.ErrBadRequest
	}
	req = NormalizeUpdateMedicalRecord(req)
	if errs := ValidateUpdateMedicalRecord(req); len(errs) > 0 {
		return model.MedicalRecord{}, validationError(errs)
	}

	doctor, err := s.doctors.FindByUserID(ctx, authUser.UserID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.MedicalRecord{}, &helper.AppError{
				Code:   "FORBIDDEN",
				Status: http.StatusForbidden,
				Detail: "user does not have a doctor profile",
			}
		}
		return model.MedicalRecord{}, helper.ErrInternal
	}

	updated, err := s.records.UpdateByDoctor(ctx, id, doctor.ID, req)
	if err != nil {
		return model.MedicalRecord{}, translateMedicalRecordError(err)
	}
	return updated, nil
}

func (s *MedicalRecordService) GetByID(ctx context.Context, authUser model.AuthUser, id string) (model.MedicalRecord, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return model.MedicalRecord{}, helper.ErrBadRequest
	}
	canReadAny := s.perms.Can(authUser.Role, "medical_record:read:any")
	if !canReadAny && authUser.Role != "patient" {
		return model.MedicalRecord{}, helper.ErrForbidden
	}

	record, err := s.records.FindByID(ctx, id)
	if err != nil {
		return model.MedicalRecord{}, translateMedicalRecordError(err)
	}
	if !canReadAny && record.PatientID != authUser.UserID {
		return model.MedicalRecord{}, &helper.AppError{
			Code:   "FORBIDDEN",
			Status: http.StatusForbidden,
			Detail: "you can only read your own medical records",
		}
	}
	return record, nil
}

func (s *MedicalRecordService) GetByAppointmentID(ctx context.Context, authUser model.AuthUser, appointmentID int64) (model.MedicalRecord, error) {
	if appointmentID <= 0 {
		return model.MedicalRecord{}, validationError(map[string]string{"appointmentId": "appointmentId tidak valid"})
	}
	canReadAny := s.perms.Can(authUser.Role, "medical_record:read:any")
	if !canReadAny && authUser.Role != "patient" {
		return model.MedicalRecord{}, helper.ErrForbidden
	}

	record, err := s.records.FindByAppointmentID(ctx, appointmentID)
	if err != nil {
		return model.MedicalRecord{}, translateMedicalRecordError(err)
	}
	if !canReadAny && record.PatientID != authUser.UserID {
		return model.MedicalRecord{}, &helper.AppError{
			Code:   "FORBIDDEN",
			Status: http.StatusForbidden,
			Detail: "you can only read your own medical records",
		}
	}
	return record, nil
}

func (s *MedicalRecordService) ListByPatient(ctx context.Context, authUser model.AuthUser, patientID int64, limit int, before string) (model.MedicalRecordPage, error) {
	if patientID <= 0 {
		return model.MedicalRecordPage{}, validationError(map[string]string{"patientId": "patientId tidak valid"})
	}
	canReadAny := s.perms.Can(authUser.Role, "medical_record:read:any")
	if !canReadAny {
		if authUser.Role != "patient" {
			return model.MedicalRecordPage{}, helper.ErrForbidden
		}
		if patientID != authUser.UserID {
			return model.MedicalRecordPage{}, &helper.AppError{
				Code:   "FORBIDDEN",
				Status: http.StatusForbidden,
				Detail: "you can only read your own medical records",
			}
		}
	}

	limit = NormalizeMedicalRecordLimit(limit)
	before = strings.TrimSpace(before)

	rows, err := s.records.FindByPatientID(ctx, patientID, limit+1, before)
	if err != nil {
		return model.MedicalRecordPage{}, translateMedicalRecordError(err)
	}

	page := model.MedicalRecordPage{Items: rows}
	if len(rows) > limit {
		page.HasMore = true
		page.Items = rows[:limit]
		page.NextCursor = page.Items[limit-1].ID
	}
	return page, nil
}

func (s *MedicalRecordService) ListMine(ctx context.Context, authUser model.AuthUser, limit int, before string) (model.MedicalRecordPage, error) {
	return s.ListByPatient(ctx, authUser, authUser.UserID, limit, before)
}

func translateMedicalRecordError(err error) error {
	switch {
	case errors.Is(err, repository.ErrInvalidID):
		return &helper.AppError{Code: "BAD_REQUEST", Status: http.StatusBadRequest, Detail: "id rekam medis tidak valid"}
	case errors.Is(err, repository.ErrNotFound):
		return helper.ErrNotFound
	case errors.Is(err, repository.ErrDuplicate):
		return helper.ErrDuplicateMedicalRecord
	case errors.Is(err, repository.ErrNotOwner):
		return &helper.AppError{Code: "FORBIDDEN", Status: http.StatusForbidden, Detail: "hanya dokter pemilik rekam medis yang dapat mengubah data ini"}
	case repository.IsMongoConnectionError(err):
		return helper.ErrServiceUnavailable
	default:
		return helper.ErrInternal
	}
}
