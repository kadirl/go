package model

import "time"

type Schedule struct {
	ID          int       `json:"id"`
	SubjectName string    `json:"subject_name"`
	DayOfWeek   int       `json:"day_of_week"`
	TimeStart   time.Time `json:"time_start"`
	TimeEnd     time.Time `json:"time_end"`
	GroupID     *int      `json:"group_id,omitempty"`
	FacultyID   *int      `json:"faculty_id,omitempty"`
	GroupName   *string   `json:"group_name,omitempty"`
}

