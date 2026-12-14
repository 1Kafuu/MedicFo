package service_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"medicfo/app/model"
	"medicfo/app/repository"
	"medicfo/app/service"
	"medicfo/helper"
	"medicfo/middleware"
	"medicfo/route"
)

var (
	_ repository.UserRepository              = (*fakeUserRepo)(nil)
	_ repository.DoctorRepository            = (*fakeDoctorRepo)(nil)
	_ repository.AppointmentLookupRepository = (*fakeAppointmentLookupRepo)(nil)
	_ repository.MedicalRecordRepository     = (*fakeMedicalRecordRepo)(nil)
	_ repository.ReviewRepository            = (*fakeReviewRepo)(nil)
	_ repository.AnalyticsRepository         = (*fakeAnalyticsRepo)(nil)
)

type fakeUserRepo struct {
	repository.UserRepository
	users map[int64]model.User
}

func (f *fakeUserRepo) FindByID(_ context.Context, id int64) (model.User, error) {
	u, ok := f.users[id]
	if !ok {
		return model.User{}, repository.ErrNotFound
	}
	return u, nil
}

type fakeDoctorRepo struct {
	repository.DoctorRepository
	doctors map[int64]model.Doctor
}

func (f *fakeDoctorRepo) FindByID(_ context.Context, id int64) (model.Doctor, error) {
	d, ok := f.doctors[id]
	if !ok {
		return model.Doctor{}, repository.ErrNotFound
	}
	return d, nil
}

func (f *fakeDoctorRepo) FindByUserID(_ context.Context, userID int64) (model.Doctor, error) {
	for _, d := range f.doctors {
		if d.UserID == userID {
			return d, nil
		}
	}
	return model.Doctor{}, repository.ErrNotFound
}

type fakeAppointmentLookupRepo struct {
	appointments map[int64]repository.AppointmentInfo
	err          error
}

func (f *fakeAppointmentLookupRepo) FindByID(_ context.Context, id int64) (repository.AppointmentInfo, error) {
	if f.err != nil {
		return repository.AppointmentInfo{}, f.err
	}
	a, ok := f.appointments[id]
	if !ok {
		return repository.AppointmentInfo{}, repository.ErrNotFound
	}
	return a, nil
}

type fakeMedicalRecordRepo struct {
	mu      sync.Mutex
	records []model.MedicalRecord
	nextSeq int
	err     error
}

func (f *fakeMedicalRecordRepo) EnsureIndexes(_ context.Context) error { return nil }

func (f *fakeMedicalRecordRepo) Create(_ context.Context, r model.MedicalRecord) (model.MedicalRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return model.MedicalRecord{}, f.err
	}
	for _, existing := range f.records {
		if existing.AppointmentID == r.AppointmentID {
			return model.MedicalRecord{}, repository.ErrDuplicate
		}
	}
	f.nextSeq++
	r.ID = "670000000000000000000" + strconv.Itoa(100+f.nextSeq)
	r.CreatedAt = time.Now().UTC().Truncate(time.Millisecond)
	if r.Symptoms == nil {
		r.Symptoms = []string{}
	}
	if r.Prescriptions == nil {
		r.Prescriptions = []model.Prescription{}
	}
	if r.LabResults == nil {
		r.LabResults = []model.LabResult{}
	}
	f.records = append(f.records, r)
	return r, nil
}

func (f *fakeMedicalRecordRepo) FindByID(_ context.Context, id string) (model.MedicalRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return model.MedicalRecord{}, f.err
	}
	if len(id) != 24 {
		return model.MedicalRecord{}, repository.ErrInvalidID
	}
	for _, r := range f.records {
		if r.ID == id {
			return r, nil
		}
	}
	return model.MedicalRecord{}, repository.ErrNotFound
}

func (f *fakeMedicalRecordRepo) FindByAppointmentID(_ context.Context, appointmentID int64) (model.MedicalRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return model.MedicalRecord{}, f.err
	}
	for _, r := range f.records {
		if r.AppointmentID == appointmentID {
			return r, nil
		}
	}
	return model.MedicalRecord{}, repository.ErrNotFound
}

func (f *fakeMedicalRecordRepo) FindByPatientID(_ context.Context, patientID int64, limit int, before string) ([]model.MedicalRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	if before != "" && len(before) != 24 {
		return nil, repository.ErrInvalidID
	}
	out := make([]model.MedicalRecord, 0)
	for i := len(f.records) - 1; i >= 0; i-- {
		r := f.records[i]
		if r.PatientID != patientID {
			continue
		}
		if before != "" && r.ID >= before {
			continue
		}
		out = append(out, r)
		if len(out) == limit {
			break
		}
	}
	return out, nil
}

func (f *fakeMedicalRecordRepo) UpdateByDoctor(_ context.Context, id string, doctorID int64, req model.UpdateMedicalRecordRequest) (model.MedicalRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return model.MedicalRecord{}, f.err
	}
	if len(id) != 24 {
		return model.MedicalRecord{}, repository.ErrInvalidID
	}
	for i, r := range f.records {
		if r.ID != id {
			continue
		}
		if r.DoctorID != doctorID {
			return model.MedicalRecord{}, repository.ErrNotOwner
		}
		if req.Diagnosis != nil {
			r.Diagnosis = *req.Diagnosis
		}
		if req.Symptoms != nil {
			r.Symptoms = *req.Symptoms
		}
		if req.VitalSigns != nil {
			r.VitalSigns = *req.VitalSigns
		}
		if req.Prescriptions != nil {
			r.Prescriptions = *req.Prescriptions
		}
		if req.LabResults != nil {
			r.LabResults = *req.LabResults
		}
		f.records[i] = r
		return r, nil
	}
	return model.MedicalRecord{}, repository.ErrNotFound
}

type fakeReviewRepo struct {
	mu        sync.Mutex
	reviews   []model.DoctorReview
	helpfulBy map[string]map[int64]bool
	nextSeq   int
	err       error
}

func newFakeReviewRepo() *fakeReviewRepo {
	return &fakeReviewRepo{
		helpfulBy: make(map[string]map[int64]bool),
	}
}

func (f *fakeReviewRepo) EnsureIndexes(_ context.Context) error { return nil }

func (f *fakeReviewRepo) Create(_ context.Context, rv model.DoctorReview) (model.DoctorReview, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return model.DoctorReview{}, f.err
	}
	for _, existing := range f.reviews {
		if existing.DoctorID == rv.DoctorID && existing.PatientID == rv.PatientID {
			return model.DoctorReview{}, repository.ErrDuplicate
		}
	}
	f.nextSeq++
	rv.ID = "680000000000000000000" + strconv.Itoa(100+f.nextSeq)
	rv.CreatedAt = time.Now().UTC().Truncate(time.Millisecond)
	if rv.Tags == nil {
		rv.Tags = []string{}
	}
	rv.Replies = []model.ReviewReply{}
	f.reviews = append(f.reviews, rv)
	return rv, nil
}

func (f *fakeReviewRepo) FindByID(_ context.Context, id string) (model.DoctorReview, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return model.DoctorReview{}, f.err
	}
	if len(id) != 24 {
		return model.DoctorReview{}, repository.ErrInvalidID
	}
	for _, r := range f.reviews {
		if r.ID == id {
			return r, nil
		}
	}
	return model.DoctorReview{}, repository.ErrNotFound
}

func (f *fakeReviewRepo) FindByDoctor(_ context.Context, q model.ReviewQuery) ([]model.DoctorReview, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	if q.Before != "" && len(q.Before) != 24 {
		return nil, repository.ErrInvalidID
	}
	out := make([]model.DoctorReview, 0)
	for i := len(f.reviews) - 1; i >= 0; i-- {
		r := f.reviews[i]
		if r.DoctorID != q.DoctorID {
			continue
		}
		if q.Tag != "" {
			matched := false
			for _, tag := range r.Tags {
				if tag == q.Tag {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		if q.Before != "" && r.ID >= q.Before {
			continue
		}
		out = append(out, r)
		if len(out) == q.Limit {
			break
		}
	}
	return out, nil
}

func (f *fakeReviewRepo) FindByPatient(_ context.Context, patientID int64, limit int, before string) ([]model.DoctorReview, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	if before != "" && len(before) != 24 {
		return nil, repository.ErrInvalidID
	}
	out := make([]model.DoctorReview, 0)
	for i := len(f.reviews) - 1; i >= 0; i-- {
		r := f.reviews[i]
		if r.PatientID != patientID {
			continue
		}
		if before != "" && r.ID >= before {
			continue
		}
		out = append(out, r)
		if len(out) == limit {
			break
		}
	}
	return out, nil
}

func (f *fakeReviewRepo) AddReply(_ context.Context, id string, reply model.ReviewReply) (model.DoctorReview, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return model.DoctorReview{}, f.err
	}
	if len(id) != 24 {
		return model.DoctorReview{}, repository.ErrInvalidID
	}
	for i, r := range f.reviews {
		if r.ID != id {
			continue
		}
		if len(r.Replies) >= repository.MaxRepliesPerReview {
			return model.DoctorReview{}, repository.ErrReplyLimit
		}
		f.nextSeq++
		reply.ID = "690000000000000000000" + strconv.Itoa(100+f.nextSeq)
		reply.CreatedAt = time.Now().UTC().Truncate(time.Millisecond)
		r.Replies = append(r.Replies, reply)
		f.reviews[i] = r
		return r, nil
	}
	return model.DoctorReview{}, repository.ErrNotFound
}

func (f *fakeReviewRepo) MarkHelpful(_ context.Context, id string, userID int64) (model.DoctorReview, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return model.DoctorReview{}, f.err
	}
	if len(id) != 24 {
		return model.DoctorReview{}, repository.ErrInvalidID
	}
	for i, r := range f.reviews {
		if r.ID != id {
			continue
		}
		if r.PatientID == userID {
			return model.DoctorReview{}, repository.ErrOwnReview
		}
		voters := f.helpfulBy[id]
		if voters == nil {
			voters = make(map[int64]bool)
			f.helpfulBy[id] = voters
		}
		if voters[userID] {
			return model.DoctorReview{}, repository.ErrAlreadyVoted
		}
		voters[userID] = true
		r.HelpfulCount++
		f.reviews[i] = r
		return r, nil
	}
	return model.DoctorReview{}, repository.ErrNotFound
}

type fakeAnalyticsRepo struct {
	diagnosisReport model.DiagnosisReport
	ratingReport    model.DoctorRatingsReport
	err             error
}

func (f *fakeAnalyticsRepo) GetDiagnosisReport(_ context.Context, _ model.DiagnosisAnalyticsQuery) (model.DiagnosisReport, error) {
	if f.err != nil {
		return model.DiagnosisReport{}, f.err
	}
	return f.diagnosisReport, nil
}

func (f *fakeAnalyticsRepo) GetDoctorRatingsReport(_ context.Context, _ model.RatingAnalyticsQuery) (model.DoctorRatingsReport, error) {
	if f.err != nil {
		return model.DoctorRatingsReport{}, f.err
	}
	return f.ratingReport, nil
}

type testAppEnv struct {
	app          *fiber.App
	jwt          *helper.JWTManager
	records      *fakeMedicalRecordRepo
	reviews      *fakeReviewRepo
	analytics    *fakeAnalyticsRepo
	appointments *fakeAppointmentLookupRepo
}

func newTestAppEnv(t *testing.T) testAppEnv {
	t.Helper()

	users := &fakeUserRepo{
		users: map[int64]model.User{
			1:  {ID: 1, Username: "admin1", Role: "admin", IsActive: true},
			2:  {ID: 2, Username: "dr_sinta", Role: "doctor", IsActive: true},
			3:  {ID: 3, Username: "dr_budi", Role: "doctor", IsActive: true},
			4:  {ID: 4, Username: "recep1", Role: "receptionist", IsActive: true},
			10: {ID: 10, Username: "patient_ani", Role: "patient", IsActive: true},
			11: {ID: 11, Username: "patient_doni", Role: "patient", IsActive: true},
		},
	}
	doctors := &fakeDoctorRepo{
		doctors: map[int64]model.Doctor{
			1: {ID: 1, UserID: 2, Name: "dr. Sinta", Specialization: "Cardiology", Phone: "08120000001"},
			2: {ID: 2, UserID: 3, Name: "dr. Budi", Specialization: "General", Phone: "08120000002"},
		},
	}
	appointments := &fakeAppointmentLookupRepo{
		appointments: map[int64]repository.AppointmentInfo{
			100: {ID: 100, PatientID: 10, DoctorID: 1, Status: "checked_in"},
			101: {ID: 101, PatientID: 11, DoctorID: 1, Status: "completed"},
			102: {ID: 102, PatientID: 10, DoctorID: 2, Status: "checked_in"},
			103: {ID: 103, PatientID: 10, DoctorID: 1, Status: "booked"},
		},
	}
	records := &fakeMedicalRecordRepo{}
	reviews := newFakeReviewRepo()
	analytics := &fakeAnalyticsRepo{
		diagnosisReport: model.DiagnosisReport{
			TotalRecords:    3,
			UniqueDiagnoses: 2,
			PeriodUnit:      "day",
			Items:           []model.DiagnosisStat{{Diagnosis: "Hypertension", Count: 2}},
			PeriodRecap:     []model.PeriodDiagnosisStat{{Period: "2026-12-01", Diagnosis: "Hypertension", Count: 2}},
		},
		ratingReport: model.DoctorRatingsReport{
			TotalReviews:  2,
			AverageRating: 4.5,
			TotalHelpful:  1,
			Distribution:  map[string]int{"1": 0, "2": 0, "3": 0, "4": 1, "5": 1},
			Doctors:       []model.DoctorRatingItem{{DoctorID: 1, ReviewCount: 2, AverageRating: 4.5, HelpfulTotal: 1}},
			TopTags:       []model.TagCount{{Tag: "ramah", Total: 2}},
		},
	}

	perms := helper.NewPermissionSet(map[string][]string{
		"admin": {
			"medical_record:write", "medical_record:read:any",
			"review:create", "review:reply", "review:read", "report:read", "report:export",
		},
		"doctor": {
			"medical_record:write", "medical_record:read:any",
			"review:reply", "review:read", "report:read",
		},
		"receptionist": {"report:export"},
		"patient":      {"review:create", "review:read"},
	})

	jwtManager := helper.NewJWTManager("test-secret-key-minimum-32-characters", "medicfo-test", 15*time.Minute)
	app := fiber.New(fiber.Config{ErrorHandler: route.ErrorHandler})
	middleware.RegisterHTTP(app, slog.New(slog.NewTextHandler(io.Discard, nil)), "http://localhost:5173")
	route.Register(app, route.Dependencies{
		JWT:                  jwtManager,
		Permissions:          perms,
		MedicalRecordService: service.NewMedicalRecordService(records, doctors, users, appointments, perms),
		ReviewService:        service.NewReviewService(reviews, doctors),
		AnalyticsService:     service.NewAnalyticsService(analytics, doctors, perms),
	})

	return testAppEnv{
		app:          app,
		jwt:          jwtManager,
		records:      records,
		reviews:      reviews,
		analytics:    analytics,
		appointments: appointments,
	}
}

func (e testAppEnv) do(t *testing.T, user *model.User, method, path, body string) (int, map[string]any) {
	t.Helper()

	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if user != nil {
		token, err := e.jwt.GenerateAccess(*user)
		if err != nil {
			t.Fatalf("generate token: %v", err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if method == "POST" || method == "PATCH" || method == "PUT" {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := e.app.Test(req, -1)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()

	var parsed map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		t.Fatalf("%s %s: invalid JSON response: %v", method, path, err)
	}
	return resp.StatusCode, parsed
}

func errorCode(body map[string]any) string {
	errs, ok := body["errors"].(map[string]any)
	if !ok || errs == nil {
		return ""
	}
	code, _ := errs["code"].(string)
	return code
}
