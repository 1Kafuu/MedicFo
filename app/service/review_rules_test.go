package service

import (
	"slices"
	"strings"
	"testing"

	"medicfo/app/model"
)

func TestNormalizeTags(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want []string
	}{
		{name: "trim and lowercase", in: []string{" Ramah ", "TEPAT-WAKTU"}, want: []string{"ramah", "tepat-waktu"}},
		{name: "deduplicate", in: []string{"Jelas", "jelas", " JELAS"}, want: []string{"jelas"}},
		{name: "drop blanks", in: []string{"", "   ", "informatif"}, want: []string{"informatif"}},
		{name: "nil returns non-nil empty slice", in: nil, want: []string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NormalizeTags(tt.in)
			if got == nil {
				t.Fatal("NormalizeTags returned nil")
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestValidateCreateReview(t *testing.T) {
	valid := model.CreateReviewRequest{
		Rating:  5,
		Comment: "Penjelasan dokter sangat jelas dan ramah.",
		Tags:    []string{"ramah", "jelas"},
	}
	if errs := ValidateCreateReview(1, valid); len(errs) != 0 {
		t.Fatalf("valid review rejected: %v", errs)
	}

	invalid := model.CreateReviewRequest{
		Rating:  6,
		Comment: "ok",
		Tags:    []string{"a", "b", "c", "d", "e", "f"},
	}
	errs := ValidateCreateReview(0, invalid)
	for _, key := range []string{"doctorId", "rating", "comment", "tags"} {
		if errs[key] == "" {
			t.Errorf("expected validation error for %s", key)
		}
	}

	longComment := model.CreateReviewRequest{
		Rating:  4,
		Comment: strings.Repeat("a", 1001),
		Tags:    []string{"x"},
	}
	errs = ValidateCreateReview(1, longComment)
	if errs["comment"] == "" || errs["tags[0]"] == "" {
		t.Errorf("expected comment length and tag length errors, got: %v", errs)
	}
}

func TestValidateReplyReview(t *testing.T) {
	if errs := ValidateReplyReview(model.ReplyReviewRequest{Body: "Terima kasih atas ulasannya."}); len(errs) != 0 {
		t.Fatalf("valid reply rejected: %v", errs)
	}
	if errs := ValidateReplyReview(model.ReplyReviewRequest{Body: "a"}); errs["body"] == "" {
		t.Error("short reply body should be rejected")
	}
}
