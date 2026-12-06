package service

import (
	"context"

	"github.com/CAATHARSIS/qr-code-api/internal/models"
	"github.com/CAATHARSIS/qr-code-api/internal/repository"
)

type QRCodeRepository interface {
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
}

type qrCodeService struct {
	repo repository.Repository
}

func NewQRCodeService(r repository.Repository) QRCodeRepository {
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

func (s *qrCodeService) CreateUser(ctx context.Context, user *models.User) (*models.User, error){
	return s.repo.CreateUser(ctx, user)
}

func (s *qrCodeService) GetUserByEmail(ctx context.Context, email string) (*models.User, error){
	return s.repo.GetUserByEmail(ctx, email)
}

func (s *qrCodeService) UpdateUser(ctx context.Context, id int, fullName string, role models.Role) (*models.User, error){
	return s.repo.UpdateUser(ctx, id, fullName, role)
}

func (s *qrCodeService) DeleteUserByID(ctx context.Context, id int) error{
	return s.repo.DeleteUserByID(ctx, id)
}

func (s *qrCodeService) GetUserByID(ctx context.Context, id int) (*models.User, error){
	return s.repo.GetUserByID(ctx, id)
}
