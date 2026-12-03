package service_test

import (
	"context"
	"net/http"
	"testing"

	"medicfo/app/model"
)

func TestAnalytics_AccessControlAndValidation(t *testing.T) {
	env := newTestAppEnv(t)
	admin := model.User{ID: 1, Username: "admin1", Role: "admin"}
	doctor := model.User{ID: 2, Username: "dr_sinta", Role: "doctor"}
	recep := model.User{ID: 4, Username: "recep1", Role: "receptionist"}
	patient := model.User{ID: 10, Username: "patient_ani", Role: "patient"}

	// Doctor and Admin can access analytics endpoints
	for _, user := range []model.User{admin, doctor} {
		for _, path := range []string{
			"/api/v1/reports/top-diagnoses?limit=10&from=2026-11-01&to=2026-12-01&period=day",
			"/api/v1/reports/medical-records/summary?period=month",
			"/api/v1/reports/doctor-ratings?doctor_id=1",
		} {
			s, b := env.do(t, &user, http.MethodGet, path, "")
			if s != http.StatusOK {
				t.Errorf("role %s GET %s = %d %v, want 200", user.Role, path, s, b)
			}
		}
	}

	// Patient and Receptionist are forbidden on clinical/review analytics
	for _, user := range []model.User{patient, recep} {
		for _, path := range []string{
			"/api/v1/reports/top-diagnoses",
			"/api/v1/reports/medical-records/summary",
			"/api/v1/reports/doctor-ratings",
		} {
			s, b := env.do(t, &user, http.MethodGet, path, "")
			if s != http.StatusForbidden || errorCode(b) != "FORBIDDEN" {
				t.Errorf("role %s GET %s = %d %s, want 403 FORBIDDEN", user.Role, path, s, errorCode(b))
			}
		}
	}

	// Invalid date range or period -> 400 VALIDATION_ERROR
	s, b := env.do(t, &doctor, http.MethodGet, "/api/v1/reports/top-diagnoses?from=2026-12-10&to=2026-12-01", "")
	if s != http.StatusBadRequest || errorCode(b) != "VALIDATION_ERROR" {
		t.Errorf("invalid range = %d %s, want 400 VALIDATION_ERROR", s, errorCode(b))
	}

	s, b = env.do(t, &doctor, http.MethodGet, "/api/v1/reports/top-diagnoses?period=yearly", "")
	if s != http.StatusBadRequest || errorCode(b) != "VALIDATION_ERROR" {
		t.Errorf("invalid period = %d %s, want 400 VALIDATION_ERROR", s, errorCode(b))
	}

	// Public doctor review summary works for known doctor and 404s for unknown doctor
	s, _ = env.do(t, nil, http.MethodGet, "/api/v1/doctors/1/reviews/summary", "")
	if s != http.StatusOK {
		t.Errorf("public review summary = %d, want 200", s)
	}
	s, _ = env.do(t, nil, http.MethodGet, "/api/v1/doctors/999/reviews/summary", "")
	if s != http.StatusNotFound {
		t.Errorf("unknown doctor summary = %d, want 404", s)
	}

	// MongoDB timeout returns 503
	env.analytics.err = context.DeadlineExceeded
	s, b = env.do(t, &admin, http.MethodGet, "/api/v1/reports/doctor-ratings", "")
	if s != http.StatusServiceUnavailable || errorCode(b) != "SERVICE_UNAVAILABLE" {
		t.Errorf("mongo timeout = %d %s, want 503 SERVICE_UNAVAILABLE", s, errorCode(b))
	}
}
