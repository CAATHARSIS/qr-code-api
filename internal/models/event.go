package models

import (
	"time"
	"uuid"
)

type Event struct {
	ID int `json:"id"`
	SubjectID int `json:"subject_id"`
	GroupID int `json:"group_id"`
	TeacherID int `json:"teacher_id"`
	ClassroomID int `json:"classroom_id"`
	StartTime time.Time `json:"start_time"`
	EndTime time.Time `json:"end_time"`
	QRSecret uuid.UUID `json:"qr_secret"`
}