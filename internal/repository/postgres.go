package repository

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	"github.com/CAATHARSIS/qr-code-api/internal/models"

	"github.com/jmoiron/sqlx"
)

var (
	ErrNotFound = errors.New("resource not found")
)

type Repository interface {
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

type repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB, log *slog.Logger) Repository {
	return &repository{db: db}
}

// Subjects

func (r *repository) CreateSubject(ctx context.Context, name string) (*models.Subject, error) {
	query := `
		INSERT INTO subjects (name)
		VALUES ($1)
		RETURNING id, name
	`

	var subject models.Subject
	err := r.db.QueryRowContext(ctx, query, name).Scan(
		&subject.ID,
		&subject.Name,
	)

	if err != nil {
		return nil, err
	}

	return &subject, nil
}

func (r *repository) DeleteSubjectByID(ctx context.Context, id int) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM subjects WHERE id = $1", id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *repository) GetSubjectByID(ctx context.Context, id int) (*models.Subject, error) {
	query := `
		SELECT
			id,
			name
		FROM
			subjects
		WHERE
			id = $1
	`

	var subject models.Subject

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&subject.ID,
		&subject.Name,
	)

	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return &subject, nil
}

func (r *repository) UpdateSubject(ctx context.Context, id int, name string) (*models.Subject, error) {
	query := `
		UPDATE
			subjects
		SET
			name = $1
		WHERE
			id = $2
		RETURNING
			id,
			name
	`

	var subject models.Subject
	err := r.db.QueryRowContext(ctx, query, name, id).Scan(
		&subject.ID,
		&subject.Name,
	)

	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return &subject, nil
}

func (r *repository) ListSubjects(ctx context.Context) ([]*models.Subject, error) {
	query := `
		SELECT
			id,
			name
		FROM
			subjects
	`

	var subjects []*models.Subject
	err := r.db.SelectContext(ctx, &subjects, query)
	if err != nil {
		return nil, err
	}

	return subjects, nil
}

// Groups

func (r *repository) CreateGroup(ctx context.Context, name string) (*models.Subject, error) {
	query := `
		INSERT INTO groups (name)
		VALUES ($1)
		RETURNING id, name
	`

	var subject models.Subject
	err := r.db.QueryRowContext(ctx, query, name).Scan(
		&subject.ID,
		&subject.Name,
	)

	if err != nil {
		return nil, err
	}

	return &subject, nil
}

func (r *repository) DeleteGroupByID(ctx context.Context, id int) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM groups WHERE id = $1", id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *repository) GetGroupByID(ctx context.Context, id int) (*models.Subject, error) {
	query := `
		SELECT
			id,
			name
		FROM
			groups
		WHERE
			id = $1
	`

	var subject models.Subject

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&subject.ID,
		&subject.Name,
	)

	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return &subject, nil
}

func (r *repository) UpdateGroup(ctx context.Context, id int, name string) (*models.Subject, error) {
	query := `
		UPDATE
			groups
		SET
			name = $1
		WHERE
			id = $2
		RETURNING
			id,
			name
	`

	var subject models.Subject
	err := r.db.QueryRowContext(ctx, query, name, id).Scan(
		&subject.ID,
		&subject.Name,
	)

	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return &subject, nil
}

func (r *repository) ListGroups(ctx context.Context) ([]*models.Subject, error) {
	query := `
		SELECT
			id,
			name
		FROM
			groups
	`

	var subjects []*models.Subject
	err := r.db.SelectContext(ctx, &subjects, query)
	if err != nil {
		return nil, err
	}

	return subjects, nil
}