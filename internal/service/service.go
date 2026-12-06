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
	CreateGroup(ctx context.Context, name string) (*models.Subject, error)
	DeleteGroupByID(ctx context.Context, id int) error
	GetGroupByID(ctx context.Context, id int) (*models.Subject, error)
	UpdateGroup(ctx context.Context, id int, name string) (*models.Subject, error)
	ListGroups(ctx context.Context) ([]*models.Subject, error)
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

func (s *qrCodeService) CreateGroup(ctx context.Context, name string) (*models.Subject, error) {
	return s.repo.CreateGroup(ctx, name)
}

func (s *qrCodeService) DeleteGroupByID(ctx context.Context, id int) error {
	return s.repo.DeleteGroupByID(ctx, id)
}

func (s *qrCodeService) GetGroupByID(ctx context.Context, id int) (*models.Subject, error) {
	return s.repo.GetGroupByID(ctx, id)
}

func (s *qrCodeService) UpdateGroup(ctx context.Context, id int, name string) (*models.Subject, error) {
	return s.repo.UpdateGroup(ctx, id, name)
}

func (s *qrCodeService) ListGroups(ctx context.Context) ([]*models.Subject, error) {
	return s.repo.ListGroups(ctx)
}