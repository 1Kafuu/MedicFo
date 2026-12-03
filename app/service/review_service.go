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

type ReviewService struct {
	reviews repository.ReviewRepository
	doctors repository.DoctorRepository
}

func NewReviewService(
	reviews repository.ReviewRepository,
	doctors repository.DoctorRepository,
) *ReviewService {
	return &ReviewService{
		reviews: reviews,
		doctors: doctors,
	}
}

func (s *ReviewService) Create(ctx context.Context, authUser model.AuthUser, doctorID int64, req model.CreateReviewRequest) (model.DoctorReview, error) {
	req.Comment = strings.TrimSpace(req.Comment)
	req.Tags = NormalizeTags(req.Tags)

	if errs := ValidateCreateReview(doctorID, req); len(errs) > 0 {
		return model.DoctorReview{}, validationError(errs)
	}

	if _, err := s.doctors.FindByID(ctx, doctorID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.DoctorReview{}, helper.ErrNotFound
		}
		return model.DoctorReview{}, helper.ErrInternal
	}

	created, err := s.reviews.Create(ctx, model.DoctorReview{
		DoctorID:        doctorID,
		PatientID:       authUser.UserID,
		PatientUsername: authUser.Username,
		Rating:          req.Rating,
		Comment:         req.Comment,
		Tags:            req.Tags,
	})
	if err != nil {
		return model.DoctorReview{}, translateReviewError(err)
	}
	return created, nil
}

func (s *ReviewService) GetByID(ctx context.Context, id string) (model.DoctorReview, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return model.DoctorReview{}, helper.ErrBadRequest
	}
	review, err := s.reviews.FindByID(ctx, id)
	if err != nil {
		return model.DoctorReview{}, translateReviewError(err)
	}
	return review, nil
}

func (s *ReviewService) ListByDoctor(ctx context.Context, q model.ReviewQuery) (model.ReviewPage, error) {
	if q.DoctorID <= 0 {
		return model.ReviewPage{}, validationError(map[string]string{"doctorId": "doctorId tidak valid"})
	}

	if _, err := s.doctors.FindByID(ctx, q.DoctorID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.ReviewPage{}, helper.ErrNotFound
		}
		return model.ReviewPage{}, helper.ErrInternal
	}

	want := NormalizeReviewLimit(q.Limit)
	q.Tag = strings.ToLower(strings.TrimSpace(q.Tag))
	q.Before = strings.TrimSpace(q.Before)
	q.Limit = want + 1

	rows, err := s.reviews.FindByDoctor(ctx, q)
	if err != nil {
		return model.ReviewPage{}, translateReviewError(err)
	}

	page := model.ReviewPage{Items: rows}
	if len(rows) > want {
		page.HasMore = true
		page.Items = rows[:want]
		page.NextCursor = page.Items[want-1].ID
	}
	return page, nil
}

func (s *ReviewService) ListMine(ctx context.Context, authUser model.AuthUser, limit int, before string) (model.ReviewPage, error) {
	want := NormalizeReviewLimit(limit)
	before = strings.TrimSpace(before)

	rows, err := s.reviews.FindByPatient(ctx, authUser.UserID, want+1, before)
	if err != nil {
		return model.ReviewPage{}, translateReviewError(err)
	}

	page := model.ReviewPage{Items: rows}
	if len(rows) > want {
		page.HasMore = true
		page.Items = rows[:want]
		page.NextCursor = page.Items[want-1].ID
	}
	return page, nil
}

func (s *ReviewService) AddReply(ctx context.Context, authUser model.AuthUser, reviewID string, req model.ReplyReviewRequest) (model.DoctorReview, error) {
	reviewID = strings.TrimSpace(reviewID)
	if reviewID == "" {
		return model.DoctorReview{}, helper.ErrBadRequest
	}
	req.Body = strings.TrimSpace(req.Body)
	if errs := ValidateReplyReview(req); len(errs) > 0 {
		return model.DoctorReview{}, validationError(errs)
	}

	review, err := s.reviews.FindByID(ctx, reviewID)
	if err != nil {
		return model.DoctorReview{}, translateReviewError(err)
	}

	if authUser.Role == "doctor" {
		doctor, docErr := s.doctors.FindByUserID(ctx, authUser.UserID)
		if docErr != nil {
			if errors.Is(docErr, repository.ErrNotFound) {
				return model.DoctorReview{}, &helper.AppError{
					Code:   "FORBIDDEN",
					Status: http.StatusForbidden,
					Detail: "user does not have a doctor profile",
				}
			}
			return model.DoctorReview{}, helper.ErrInternal
		}
		if doctor.ID != review.DoctorID {
			return model.DoctorReview{}, &helper.AppError{
				Code:   "FORBIDDEN",
				Status: http.StatusForbidden,
				Detail: "you can only reply to reviews for your own profile",
			}
		}
	}

	updated, err := s.reviews.AddReply(ctx, reviewID, model.ReviewReply{
		UserID: authUser.UserID,
		Body:   req.Body,
	})
	if err != nil {
		return model.DoctorReview{}, translateReviewError(err)
	}
	return updated, nil
}

func (s *ReviewService) MarkHelpful(ctx context.Context, authUser model.AuthUser, reviewID string) (model.DoctorReview, error) {
	reviewID = strings.TrimSpace(reviewID)
	if reviewID == "" {
		return model.DoctorReview{}, helper.ErrBadRequest
	}
	updated, err := s.reviews.MarkHelpful(ctx, reviewID, authUser.UserID)
	if err != nil {
		return model.DoctorReview{}, translateReviewError(err)
	}
	return updated, nil
}

func translateReviewError(err error) error {
	switch {
	case errors.Is(err, repository.ErrInvalidID):
		return &helper.AppError{Code: "BAD_REQUEST", Status: http.StatusBadRequest, Detail: "id ulasan tidak valid"}
	case errors.Is(err, repository.ErrNotFound):
		return helper.ErrNotFound
	case errors.Is(err, repository.ErrDuplicate):
		return helper.ErrDuplicateReview
	case errors.Is(err, repository.ErrOwnReview):
		return helper.ErrOwnReview
	case errors.Is(err, repository.ErrAlreadyVoted):
		return helper.ErrAlreadyVoted
	case errors.Is(err, repository.ErrReplyLimit):
		return helper.ErrReplyLimit
	case repository.IsMongoConnectionError(err):
		return helper.ErrServiceUnavailable
	default:
		return helper.ErrInternal
	}
}
