package service

import (
	"context"
	"errors"
	"time"
	"uuid"

	"github.com/CAATHARSIS/qr-code-api/internal/models"
	"github.com/CAATHARSIS/qr-code-api/internal/repository"
)

type QRCodeService interface {
	//Subjects
	CreateSubject(ctx context.Context, name string) (*models.Subject, error)
	DeleteSubjectByID(ctx context.Context, id int) error
	GetSubjectByID(ctx context.Context, id int) (*models.Subject, error)
	UpdateSubject(ctx context.Context, id int, name string) (*models.Subject, error)
	ListSubjects(ctx context.Context) ([]*models.Subject, error)

	//Groups
	CreateGroup(ctx context.Context, name string) (*models.Group, error)
	DeleteGroupByID(ctx context.Context, id int) error
	GetGroupByID(ctx context.Context, id int) (*models.Group, error)
	UpdateGroup(ctx context.Context, id int, name string) (*models.Group, error)
	ListGroups(ctx context.Context) ([]*models.Group, error)

	//Classrooms
	CreateClassroom(ctx context.Context, name string) (*models.Classroom, error)
	DeleteClassroomByID(ctx context.Context, id int) error
	GetClassroomByID(ctx context.Context, id int) (*models.Classroom, error)
	UpdateClassroom(ctx context.Context, id int, name string) (*models.Classroom, error)
	ListClassrooms(ctx context.Context) ([]*models.Classroom, error)

	//Users
	CreateUser(ctx context.Context, user *models.User) (*models.User, error)
	GetUserByID(ctx context.Context, id int) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	UpdateUser(ctx context.Context, id int, fullName string, role models.Role) (*models.User, error)
	DeleteUserByID(ctx context.Context, id int) error

	//Events
	CreateEvent(ctx context.Context, event *models.Event) (*models.Event, error)
	GetQRSecret(ctx context.Context, eventID int) (uuid.UUID, error)
	RotateQRSecret(ctx context.Context, eventID int) (uuid.UUID, error)
	ScanQR(ctx context.Context, secretStr string, studentID int) (*models.AttendanceRecord, error)
	MarkManual(ctx context.Context, eventID, studentID int) (*models.AttendanceRecord, error)
	GetEventAttendances(ctx context.Context, eventID int) ([]*models.AttendanceRecord, error)
}

type qrCodeService struct {
	repo repository.Repository
}

func NewQRCodeService(r repository.Repository) QRCodeService {
	return &qrCodeService{repo: r}
}

//Subjects

func (s *qrCodeService) CreateSubject(ctx context.Context, name string) (*models.Subject, error) {
	return s.repo.CreateSubject(ctx, name)
}

func (s *qrCodeService) DeleteSubjectByID(ctx context.Context, id int) error {
	return s.repo.DeleteSubjectByID(ctx, id)
}

func (s *qrCodeService) GetSubjectByID(ctx context.Context, id int) (*models.Subject, error) {
	return s.repo.GetSubjectByID(ctx, id)
}

func (s *qrCodeService) UpdateSubject(ctx context.Context, id int, name string) (*models.Subject, error) {
	return s.repo.UpdateSubject(ctx, id, name)
}

func (s *qrCodeService) ListSubjects(ctx context.Context) ([]*models.Subject, error) {
	return s.repo.ListSubjects(ctx)
}

//Groups

func (s *qrCodeService) CreateGroup(ctx context.Context, name string) (*models.Group, error) {
	return s.repo.CreateGroup(ctx, name)
}

func (s *qrCodeService) DeleteGroupByID(ctx context.Context, id int) error {
	return s.repo.DeleteGroupByID(ctx, id)
}

func (s *qrCodeService) GetGroupByID(ctx context.Context, id int) (*models.Group, error) {
	return s.repo.GetGroupByID(ctx, id)
}

func (s *qrCodeService) UpdateGroup(ctx context.Context, id int, name string) (*models.Group, error) {
	return s.repo.UpdateGroup(ctx, id, name)
}

func (s *qrCodeService) ListGroups(ctx context.Context) ([]*models.Group, error) {
	return s.repo.ListGroups(ctx)
}

//Classrooms

func (s *qrCodeService) CreateClassroom(ctx context.Context, name string) (*models.Classroom, error) {
	return s.repo.CreateClassroom(ctx, name)
}

func (s *qrCodeService) DeleteClassroomByID(ctx context.Context, id int) error {
	return s.repo.DeleteClassroomByID(ctx, id)
}

func (s *qrCodeService) GetClassroomByID(ctx context.Context, id int) (*models.Classroom, error) {
	return s.repo.GetClassroomByID(ctx, id)
}

func (s *qrCodeService) UpdateClassroom(ctx context.Context, id int, name string) (*models.Classroom, error) {
	return s.repo.UpdateClassroom(ctx, id, name)
}

func (s *qrCodeService) ListClassrooms(ctx context.Context) ([]*models.Classroom, error) {
	return s.repo.ListClassrooms(ctx)
}

//Users

func (s *qrCodeService) CreateUser(ctx context.Context, user *models.User) (*models.User, error) {
	return s.repo.CreateUser(ctx, user)
}

func (s *qrCodeService) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	return s.repo.GetUserByEmail(ctx, email)
}

func (s *qrCodeService) UpdateUser(ctx context.Context, id int, fullName string, role models.Role) (*models.User, error) {
	return s.repo.UpdateUser(ctx, id, fullName, role)
}

func (s *qrCodeService) DeleteUserByID(ctx context.Context, id int) error {
	return s.repo.DeleteUserByID(ctx, id)
}

func (s *qrCodeService) GetUserByID(ctx context.Context, id int) (*models.User, error) {
	return s.repo.GetUserByID(ctx, id)
}

//Events

var (
	ErrInvalidQRCode  = errors.New("invalid or expired qr code")
	ErrEventNotActive = errors.New("event is not currently active")
	ErrInvalidTime    = errors.New("end_time must be after start_time")
)

func (s *qrCodeService) CreateEvent(ctx context.Context, event *models.Event) (*models.Event, error) {
	if !event.EndTime.After(event.StartTime) {
		return nil, ErrInvalidTime
	}

	event.QRSecret = uuid.New()

	return s.repo.CreateEvent(ctx, event)
}

func (s *qrCodeService) GetQRSecret(ctx context.Context, eventID int) (uuid.UUID, error) {
	event, err := s.repo.GetEventByID(ctx, eventID)
	if err != nil {
		return uuid.Nil(), err
	}
	return event.QRSecret, nil
}

func (s *qrCodeService) RotateQRSecret(ctx context.Context, eventID int) (uuid.UUID, error) {
	newSecret := uuid.New()
	if err := s.repo.UpdateEventQRSecret(ctx, eventID, newSecret); err != nil {
		return uuid.Nil(), err
	}
	return newSecret, nil
}

func (s *qrCodeService) ScanQR(ctx context.Context, secretStr string, studentID int) (*models.AttendanceRecord, error) {
	secret, err := uuid.Parse(secretStr)
	if err != nil {
		return nil, ErrInvalidQRCode
	}

	event, err := s.repo.GetEventByQRSecret(ctx, secret)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrInvalidQRCode
		}
		return nil, err
	}

	now := time.Now().UTC()
	if now.Before(event.StartTime.Add(-10*time.Minute)) || now.After(event.EndTime) {
		return nil, ErrEventNotActive
	}

	record := &models.AttendanceRecord{
		EventID:   event.ID,
		StudentID: studentID,
		MarkedAt:  now,
		MarkedBy:  models.StudentScan,
	}

	return s.repo.CreateAttendance(ctx, record)
}

func (s *qrCodeService) MarkManual(ctx context.Context, eventID, studentID int) (*models.AttendanceRecord, error) {
	if _, err := s.repo.GetEventByID(ctx, eventID); err != nil {
		return nil, err
	}

	record := &models.AttendanceRecord{
		EventID:   eventID,
		StudentID: studentID,
		MarkedAt:  time.Now().UTC(),
		MarkedBy:  models.TeacherManual,
	}

	return s.repo.CreateAttendance(ctx, record)
}

func (s *qrCodeService) GetEventAttendances(ctx context.Context, eventID int) ([]*models.AttendanceRecord, error) {
	return s.repo.ListAttendanceByEvent(ctx, eventID)
}
