package models

type User struct {
	ID int `json:"id"`
	Email string `json:"email"`
	PasswordHash string `json:"password_hash"`
	FullName string `json:"full_name"`
}

type Role string

const (
	TeacherRole Role = "teacher"
	StudentRole Role = "student"
)