package service

import (
	"context"
	"errors"

	"medicfo/app/model"
	"medicfo/app/repository"
	"medicfo/helper"
)

type AnalyticsService struct {
	analytics repository.AnalyticsRepository
	doctors   repository.DoctorRepository
	perms     *helper.PermissionSet
}

func NewAnalyticsService(
	analytics repository.AnalyticsRepository,
	doctors repository.DoctorRepository,
	perms *helper.PermissionSet,
) *AnalyticsService {
	return &AnalyticsService{
		analytics: analytics,
		doctors:   doctors,
		perms:     perms,
	}
}

func (s *AnalyticsService) ensureReportViewer(role string) error {
	if role != "admin" && role != "doctor" {
		return helper.ErrForbidden
	}
	if !s.perms.Can(role, "report:read") {
		return helper.ErrForbidden
	}
	return nil
}

func (s *AnalyticsService) GetDiagnosisReport(ctx context.Context, authUser model.AuthUser, limit int, fromRaw, toRaw, periodRaw string, doctorID *int64) (model.DiagnosisReport, error) {
	if err := s.ensureReportViewer(authUser.Role); err != nil {
		return model.DiagnosisReport{}, err
	}

	fromPtr, toPtr, errs := ParseDateRange(fromRaw, toRaw)
	period, ok := NormalizeAnalyticsPeriod(periodRaw)
	if !ok {
		errs["period"] = "period harus bernilai day atau month"
	}
	if doctorID != nil && *doctorID <= 0 {
		errs["doctor_id"] = "doctor_id harus bernilai positif"
	}
	if len(errs) > 0 {
		return model.DiagnosisReport{}, validationError(errs)
	}

	report, err := s.analytics.GetDiagnosisReport(ctx, model.DiagnosisAnalyticsQuery{
		DoctorID: doctorID,
		From:     fromPtr,
		To:       toPtr,
		Limit:    NormalizeAnalyticsLimit(limit),
		Period:   period,
	})
	if err != nil {
		if repository.IsMongoConnectionError(err) {
			return model.DiagnosisReport{}, helper.ErrServiceUnavailable
		}
		return model.DiagnosisReport{}, helper.ErrInternal
	}
	return report, nil
}

func (s *AnalyticsService) GetDoctorRatingsReport(ctx context.Context, authUser model.AuthUser, doctorID *int64, fromRaw, toRaw string) (model.DoctorRatingsReport, error) {
	if err := s.ensureReportViewer(authUser.Role); err != nil {
		return model.DoctorRatingsReport{}, err
	}

	fromPtr, toPtr, errs := ParseDateRange(fromRaw, toRaw)
	if doctorID != nil && *doctorID <= 0 {
		errs["doctor_id"] = "doctor_id harus bernilai positif"
	}
	if len(errs) > 0 {
		return model.DoctorRatingsReport{}, validationError(errs)
	}

	report, err := s.analytics.GetDoctorRatingsReport(ctx, model.RatingAnalyticsQuery{
		DoctorID: doctorID,
		From:     fromPtr,
		To:       toPtr,
	})
	if err != nil {
		if repository.IsMongoConnectionError(err) {
			return model.DoctorRatingsReport{}, helper.ErrServiceUnavailable
		}
		return model.DoctorRatingsReport{}, helper.ErrInternal
	}
	return report, nil
}

func (s *AnalyticsService) GetDoctorReviewSummary(ctx context.Context, doctorID int64) (model.DoctorRatingsReport, error) {
	if doctorID <= 0 {
		return model.DoctorRatingsReport{}, validationError(map[string]string{"doctorId": "doctorId tidak valid"})
	}
	if _, err := s.doctors.FindByID(ctx, doctorID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.DoctorRatingsReport{}, helper.ErrNotFound
		}
		return model.DoctorRatingsReport{}, helper.ErrInternal
	}

	report, err := s.analytics.GetDoctorRatingsReport(ctx, model.RatingAnalyticsQuery{
		DoctorID: &doctorID,
	})
	if err != nil {
		if repository.IsMongoConnectionError(err) {
			return model.DoctorRatingsReport{}, helper.ErrServiceUnavailable
		}
		return model.DoctorRatingsReport{}, helper.ErrInternal
	}
	return report, nil
}
