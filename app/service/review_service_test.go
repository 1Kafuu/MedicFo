package service_test

import (
	"context"
	"net/http"
	"testing"

	"medicfo/app/model"
)

const validReviewJSON = `{"rating": 5, "comment": "Dokter sangat ramah dan jelas.", "tags": ["Ramah", "ramah", "Jelas"]}`

func TestDoctorReview_FlowAndAuthorization(t *testing.T) {
	env := newTestAppEnv(t)
	patient10 := model.User{ID: 10, Username: "patient_ani", Role: "patient"}
	patient11 := model.User{ID: 11, Username: "patient_doni", Role: "patient"}
	doctor1 := model.User{ID: 2, Username: "dr_sinta", Role: "doctor"}
	doctor2 := model.User{ID: 3, Username: "dr_budi", Role: "doctor"}

	// Patient creates review for doctor 1 -> 201
	s, b := env.do(t, &patient10, http.MethodPost, "/api/v1/doctors/1/reviews", validReviewJSON)
	if s != http.StatusCreated {
		t.Fatalf("create review = %d %v, want 201", s, b)
	}
	reviewID := b["data"].(map[string]any)["id"].(string)
	tags := b["data"].(map[string]any)["tags"].([]any)
	if len(tags) != 2 || tags[0] != "ramah" || tags[1] != "jelas" {
		t.Errorf("normalized tags = %v, want [ramah jelas]", tags)
	}

	// Duplicate review by same patient for same doctor -> 409 DUPLICATE_REVIEW
	s, b = env.do(t, &patient10, http.MethodPost, "/api/v1/doctors/1/reviews", validReviewJSON)
	if s != http.StatusConflict || errorCode(b) != "DUPLICATE_REVIEW" {
		t.Errorf("duplicate review = %d %s, want 409 DUPLICATE_REVIEW", s, errorCode(b))
	}

	// Doctor cannot create review -> 403
	s, _ = env.do(t, &doctor1, http.MethodPost, "/api/v1/doctors/1/reviews", validReviewJSON)
	if s != http.StatusForbidden {
		t.Errorf("doctor create review = %d, want 403", s)
	}

	// Public can list doctor reviews and filter by tag
	s, b = env.do(t, nil, http.MethodGet, "/api/v1/doctors/1/reviews?tag=ramah", "")
	if s != http.StatusOK {
		t.Fatalf("public list reviews = %d, want 200", s)
	}
	items := b["data"].(map[string]any)["items"].([]any)
	if len(items) != 1 {
		t.Errorf("review count = %d, want 1", len(items))
	}

	// Patient can view own reviews
	s, b = env.do(t, &patient10, http.MethodGet, "/api/v1/reviews/mine", "")
	if s != http.StatusOK {
		t.Fatalf("list mine = %d, want 200", s)
	}
	if len(b["data"].(map[string]any)["items"].([]any)) != 1 {
		t.Error("expected 1 review in /reviews/mine")
	}

	// Doctor 2 cannot reply to Doctor 1's review -> 403
	s, b = env.do(t, &doctor2, http.MethodPost, "/api/v1/reviews/"+reviewID+"/replies", `{"body":"Terima kasih"}`)
	if s != http.StatusForbidden || errorCode(b) != "FORBIDDEN" {
		t.Errorf("other doctor reply = %d %s, want 403 FORBIDDEN", s, errorCode(b))
	}

	// Doctor 1 replies to their own review -> 201
	s, b = env.do(t, &doctor1, http.MethodPost, "/api/v1/reviews/"+reviewID+"/replies", `{"body":"Terima kasih kembali!"}`)
	if s != http.StatusCreated {
		t.Fatalf("doctor reply = %d %v, want 201", s, b)
	}
	replies := b["data"].(map[string]any)["replies"].([]any)
	if len(replies) != 1 {
		t.Errorf("replies count = %d, want 1", len(replies))
	}

	// Author cannot mark own review helpful -> 409 OWN_REVIEW
	s, b = env.do(t, &patient10, http.MethodPost, "/api/v1/reviews/"+reviewID+"/helpful", "")
	if s != http.StatusConflict || errorCode(b) != "OWN_REVIEW" {
		t.Errorf("own helpful = %d %s, want 409 OWN_REVIEW", s, errorCode(b))
	}

	// Another user marks review helpful -> 200
	s, b = env.do(t, &patient11, http.MethodPost, "/api/v1/reviews/"+reviewID+"/helpful", "")
	if s != http.StatusOK {
		t.Fatalf("mark helpful = %d %v, want 200", s, b)
	}
	if count := b["data"].(map[string]any)["helpfulCount"].(float64); count != 1 {
		t.Errorf("helpfulCount = %v, want 1", count)
	}

	// Repeated helpful by same user -> 409 ALREADY_VOTED
	s, b = env.do(t, &patient11, http.MethodPost, "/api/v1/reviews/"+reviewID+"/helpful", "")
	if s != http.StatusConflict || errorCode(b) != "ALREADY_VOTED" {
		t.Errorf("repeat helpful = %d %s, want 409 ALREADY_VOTED", s, errorCode(b))
	}
}

func TestDoctorReview_ValidationNotFoundAndMongoError(t *testing.T) {
	env := newTestAppEnv(t)
	patient10 := model.User{ID: 10, Username: "patient_ani", Role: "patient"}

	// Doctor not found -> 404
	s, b := env.do(t, &patient10, http.MethodPost, "/api/v1/doctors/999/reviews", validReviewJSON)
	if s != http.StatusNotFound || errorCode(b) != "NOT_FOUND" {
		t.Errorf("unknown doctor = %d %s, want 404 NOT_FOUND", s, errorCode(b))
	}

	// Invalid rating -> 400
	s, b = env.do(t, &patient10, http.MethodPost, "/api/v1/doctors/1/reviews", `{"rating":0,"comment":"Komentar valid"}`)
	if s != http.StatusBadRequest || errorCode(b) != "VALIDATION_ERROR" {
		t.Errorf("invalid rating = %d %s, want 400 VALIDATION_ERROR", s, errorCode(b))
	}

	// Mongo connection error -> 503
	env.reviews.err = context.DeadlineExceeded
	s, b = env.do(t, nil, http.MethodGet, "/api/v1/doctors/1/reviews", "")
	if s != http.StatusServiceUnavailable || errorCode(b) != "SERVICE_UNAVAILABLE" {
		t.Errorf("mongo timeout = %d %s, want 503 SERVICE_UNAVAILABLE", s, errorCode(b))
	}
}
