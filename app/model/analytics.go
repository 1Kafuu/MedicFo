package model

import "time"

type DiagnosisStat struct {
	Diagnosis string `json:"diagnosis"`
	Count     int    `json:"count"`
}

type PeriodDiagnosisStat struct {
	Period    string `json:"period"`
	Diagnosis string `json:"diagnosis"`
	Count     int    `json:"count"`
}

type DiagnosisReport struct {
	TotalRecords    int                   `json:"totalRecords"`
	UniqueDiagnoses int                   `json:"uniqueDiagnoses"`
	PeriodUnit      string                `json:"periodUnit"`
	Items           []DiagnosisStat       `json:"items"`
	PeriodRecap     []PeriodDiagnosisStat `json:"periodRecap"`
}

type TagCount struct {
	Tag   string `json:"tag"`
	Total int    `json:"total"`
}

type DoctorRatingItem struct {
	DoctorID      int64          `json:"doctorId"`
	ReviewCount   int            `json:"reviewCount"`
	AverageRating float64        `json:"averageRating"`
	HelpfulTotal  int            `json:"helpfulTotal"`
	Distribution  map[string]int `json:"distribution"`
}

type DoctorRatingsReport struct {
	TotalReviews  int                `json:"totalReviews"`
	AverageRating float64            `json:"averageRating"`
	TotalHelpful  int                `json:"totalHelpful"`
	Distribution  map[string]int     `json:"distribution"`
	Doctors       []DoctorRatingItem `json:"doctors"`
	TopTags       []TagCount         `json:"topTags"`
}

type DiagnosisAnalyticsQuery struct {
	DoctorID *int64
	From     *time.Time
	To       *time.Time
	Limit    int
	Period   string
}

type RatingAnalyticsQuery struct {
	DoctorID *int64
	From     *time.Time
	To       *time.Time
}
