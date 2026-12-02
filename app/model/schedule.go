package model

import "time"

type Schedule struct {
	ID        int64     `json:"id"`
	DoctorID  int64     `json:"doctorId"`
	DayOfWeek int       `json:"dayOfWeek"`
	StartTime string    `json:"startTime"`
	EndTime   string    `json:"endTime"`
	Quota     int       `json:"quota"`
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"-"`
}

type CreateScheduleRequest struct {
	DoctorID  int64  `json:"doctorId"`
	DayOfWeek int    `json:"dayOfWeek"`
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`
	Quota     int    `json:"quota"`
}

type UpdateScheduleRequest struct {
	DayOfWeek int    `json:"dayOfWeek"`
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`
	Quota     int    `json:"quota"`
	Version   int    `json:"version"`
}
