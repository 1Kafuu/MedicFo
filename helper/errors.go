package helper

import (
	"errors"
	"net/http"
)

// AppError: error domain yang tahu kode & status HTTP-nya.
type AppError struct {
	Code   string
	Status int
	Detail string
}

func (e *AppError) Error() string { return e.Code + ": " + e.Detail }

// Sentinel error domain — daftar kode error baku sistem.
var (
	ErrInvalidCredentials     = &AppError{Code: "INVALID_CREDENTIALS", Status: http.StatusUnauthorized, Detail: "email or password is wrong"}
	ErrRateLimited            = &AppError{Code: "RATE_LIMITED", Status: http.StatusTooManyRequests, Detail: "too many attempts, try again later"}
	ErrVersionConflict        = &AppError{Code: "VERSION_CONFLICT", Status: http.StatusConflict, Detail: "data was modified, reload and retry"}
	ErrQuotaExceeded          = &AppError{Code: "QUOTA_EXCEEDED", Status: http.StatusConflict, Detail: "doctor schedule quota is full"}
	ErrForbidden              = &AppError{Code: "FORBIDDEN", Status: http.StatusForbidden, Detail: "you do not have access to this resource"}
	ErrDuplicateReview        = &AppError{Code: "DUPLICATE_REVIEW", Status: http.StatusConflict, Detail: "you already reviewed this doctor"}
	ErrDuplicateMedicalRecord = &AppError{Code: "DUPLICATE_MEDICAL_RECORD", Status: http.StatusConflict, Detail: "medical record for this appointment already exists"}
	ErrOwnReview              = &AppError{Code: "OWN_REVIEW", Status: http.StatusConflict, Detail: "cannot mark your own review as helpful"}
	ErrAlreadyVoted           = &AppError{Code: "ALREADY_VOTED", Status: http.StatusConflict, Detail: "you have already marked this review as helpful"}
	ErrReplyLimit             = &AppError{Code: "REPLY_LIMIT", Status: http.StatusConflict, Detail: "reply limit for this review has been reached"}
	ErrNotFound               = &AppError{Code: "NOT_FOUND", Status: http.StatusNotFound, Detail: "resource not found"}
	ErrTokenExpired           = &AppError{Code: "TOKEN_EXPIRED", Status: http.StatusUnauthorized, Detail: "token has expired"}
	ErrUnauthorized           = &AppError{Code: "UNAUTHORIZED", Status: http.StatusUnauthorized, Detail: "authentication required"}
	ErrInternal               = &AppError{Code: "INTERNAL_ERROR", Status: http.StatusInternalServerError, Detail: "internal server error"}
	ErrBadRequest             = &AppError{Code: "BAD_REQUEST", Status: http.StatusBadRequest, Detail: "request body tidak valid"}
	ErrDuplicateUser          = &AppError{Code: "DUPLICATE_USER", Status: http.StatusConflict, Detail: "username atau email sudah terdaftar"}
	ErrDuplicateDoctor        = &AppError{Code: "DUPLICATE_DOCTOR", Status: http.StatusConflict, Detail: "user ini sudah memiliki profil dokter"}
	ErrDuplicateAppointment   = &AppError{Code: "DUPLICATE_APPOINTMENT", Status: http.StatusConflict, Detail: "you already have an active appointment for this schedule and date"}
	ErrInvalidTransition      = &AppError{Code: "INVALID_STATUS_TRANSITION", Status: http.StatusConflict, Detail: "appointment status cannot be changed this way"}
	ErrUnsupportedMediaType   = &AppError{Code: "UNSUPPORTED_MEDIA_TYPE", Status: http.StatusUnsupportedMediaType, Detail: "content type must be application/json"}
	ErrServiceUnavailable     = &AppError{Code: "SERVICE_UNAVAILABLE", Status: http.StatusServiceUnavailable, Detail: "service temporarily unavailable"}
)

// AsAppError mengubah error apa pun menjadi *AppError.
func AsAppError(err error) *AppError {
	var ae *AppError
	if errors.As(err, &ae) {
		return ae
	}
	return ErrInternal
}
