package models

import "time"

type Attendance_record struct { 
	ID        int       `json:"id"`
	EventID   int       `json:"event_id"`
	StudentID int       `json:"student_id"`
	MarkedAt  time.Time `json:"marked_at"`
	MarkedBy  Mark      `json:"marked_by"`
}

type Mark string

const (
	StudentScan   Mark = "student_scan"
	TeacherManual Mark = "teacher_manual"
)
