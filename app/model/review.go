package model

import "time"

type ReviewReply struct {
	ID        string    `json:"id"`
	UserID    int64     `json:"userId"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"createdAt"`
}

type DoctorReview struct {
	ID              string        `json:"id"`
	DoctorID        int64         `json:"doctorId"`
	PatientID       int64         `json:"patientId"`
	PatientUsername string        `json:"patientUsername"`
	Rating          int           `json:"rating"`
	Comment         string        `json:"comment"`
	Tags            []string      `json:"tags"`
	Replies         []ReviewReply `json:"replies"`
	HelpfulCount    int           `json:"helpfulCount"`
	CreatedAt       time.Time     `json:"createdAt"`
}

type CreateReviewRequest struct {
	Rating  int      `json:"rating"`
	Comment string   `json:"comment"`
	Tags    []string `json:"tags"`
}

type ReplyReviewRequest struct {
	Body string `json:"body"`
}

type ReviewQuery struct {
	DoctorID int64
	Tag      string
	Before   string
	Limit    int
}

type ReviewPage struct {
	Items      []DoctorReview `json:"items"`
	NextCursor string         `json:"nextCursor,omitempty"`
	HasMore    bool           `json:"hasMore"`
}
