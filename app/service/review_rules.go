package service

import (
	"fmt"
	"strings"

	"medicfo/app/model"
)

const (
	defaultReviewLimit = 10
	maxReviewLimit     = 50
)

func NormalizeReviewLimit(limit int) int {
	switch {
	case limit <= 0:
		return defaultReviewLimit
	case limit > maxReviewLimit:
		return maxReviewLimit
	}
	return limit
}

// NormalizeTags merapikan tag sebelum disimpan: huruf kecil, tanpa spasi tepi, tanpa duplikat.
func NormalizeTags(tags []string) []string {
	return NormalizeStringList(tags, true)
}

func ValidateCreateReview(doctorID int64, req model.CreateReviewRequest) map[string]string {
	errs := make(map[string]string)

	if doctorID <= 0 {
		errs["doctorId"] = "doctorId tidak valid"
	}
	if req.Rating < 1 || req.Rating > 5 {
		errs["rating"] = "rating harus antara 1 sampai 5"
	}
	comment := strings.TrimSpace(req.Comment)
	switch {
	case comment == "":
		errs["comment"] = "comment wajib diisi"
	case len(comment) < 5:
		errs["comment"] = "comment minimal 5 karakter"
	case len(comment) > 1000:
		errs["comment"] = "comment maksimal 1000 karakter"
	}

	if len(req.Tags) > 5 {
		errs["tags"] = "tags maksimal 5 item"
	} else {
		for i, tag := range req.Tags {
			if len(tag) < 2 || len(tag) > 30 {
				errs[fmt.Sprintf("tags[%d]", i)] = "panjang tag harus 2-30 karakter"
			}
		}
	}

	return errs
}

func ValidateReplyReview(req model.ReplyReviewRequest) map[string]string {
	errs := make(map[string]string)
	body := strings.TrimSpace(req.Body)
	switch {
	case body == "":
		errs["body"] = "body wajib diisi"
	case len(body) < 2:
		errs["body"] = "body minimal 2 karakter"
	case len(body) > 1000:
		errs["body"] = "body maksimal 1000 karakter"
	}
	return errs
}
