package models

type User struct {
	ID int `json:"id"`
	Email string `json:"email"`
	PasswordHash string `json:"-"`
	FullName string `json:"full_name"`
	Role Role `json:"role"`
}

type Role string

const (
	TeacherRole Role = "teacher"
	StudentRole Role = "student"
)