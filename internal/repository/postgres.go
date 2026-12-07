package repository

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"uuid"

	"github.com/CAATHARSIS/qr-code-api/internal/models"
	"github.com/lib/pq"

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

	//Event
	CreateEvent(ctx context.Context, event *models.Event) (*models.Event, error)
	GetEventByID(ctx context.Context, id int) (*models.Event, error)
	GetEventByQRSecret(ctx context.Context, secret uuid.UUID) (*models.Event, error)
	UpdateEventQRSecret(ctx context.Context, id int, newSecret uuid.UUID) error
	CreateAttendance(ctx context.Context, record *models.AttendanceRecord) (*models.AttendanceRecord, error)
	ListAttendanceByEvent(ctx context.Context, eventID int) ([]*models.AttendanceRecord, error)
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

func (r *repository) CreateGroup(ctx context.Context, name string) (*models.Group, error) {
	query := `
		INSERT INTO groups (name)
		VALUES ($1)
		RETURNING id, name
	`

	var group models.Group
	err := r.db.QueryRowContext(ctx, query, name).Scan(
		&group.ID,
		&group.Name,
	)

	if err != nil {
		return nil, err
	}

	return &group, nil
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

func (r *repository) GetGroupByID(ctx context.Context, id int) (*models.Group, error) {
	query := `
		SELECT
			id,
			name
		FROM
			groups
		WHERE
			id = $1
	`

	var group models.Group

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&group.ID,
		&group.Name,
	)

	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return &group, nil
}

func (r *repository) UpdateGroup(ctx context.Context, id int, name string) (*models.Group, error) {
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

	var group models.Group
	err := r.db.QueryRowContext(ctx, query, name, id).Scan(
		&group.ID,
		&group.Name,
	)

	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return &group, nil
}

func (r *repository) ListGroups(ctx context.Context) ([]*models.Group, error) {
	query := `
		SELECT
			id,
			name
		FROM
			groups
	`

	var groups []*models.Group
	err := r.db.SelectContext(ctx, &groups, query)
	if err != nil {
		return nil, err
	}

	return groups, nil
}

//Classrooms

func (r *repository) CreateClassroom(ctx context.Context, name string) (*models.Classroom, error) {
	query := `
		INSERT INTO classrooms (name)
		VALUES ($1)
		RETURNING id, name
	`

	var classroom models.Classroom
	err := r.db.QueryRowContext(ctx, query, name).Scan(
		&classroom.ID,
		&classroom.Name,
	)

	if err != nil {
		return nil, err
	}

	return &classroom, nil
}

func (r *repository) DeleteClassroomByID(ctx context.Context, id int) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM Classrooms WHERE id = $1", id)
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

func (r *repository) GetClassroomByID(ctx context.Context, id int) (*models.Classroom, error) {
	query := `
		SELECT
			id,
			name
		FROM
			classrooms
		WHERE
			id = $1
	`

	var classroom models.Classroom

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&classroom.ID,
		&classroom.Name,
	)

	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return &classroom, nil
}

func (r *repository) UpdateClassroom(ctx context.Context, id int, name string) (*models.Classroom, error) {
	query := `
		UPDATE
			classrooms
		SET
			name = $1
		WHERE
			id = $2
		RETURNING
			id,
			name
	`

	var classroom models.Classroom
	err := r.db.QueryRowContext(ctx, query, name, id).Scan(
		&classroom.ID,
		&classroom.Name,
	)

	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return &classroom, nil
}

func (r *repository) ListClassrooms(ctx context.Context) ([]*models.Classroom, error) {
	query := `
		SELECT
			id,
			name
		FROM
			classrooms
	`

	var classrooms []*models.Classroom
	err := r.db.SelectContext(ctx, &classrooms, query)
	if err != nil {
		return nil, err
	}

	return classrooms, nil
}

//Users

var (
	ErrDuplicateEmail = errors.New("email already exists")
)

func (r *repository) CreateUser(ctx context.Context, user *models.User) (*models.User, error) {
	query := `
		INSERT INTO users (email, password_hash, full_name, role)
		VALUES ($1, $2, $3, $4)
		RETURNING id, email, full_name, role
	`

	var created models.User
	err := r.db.QueryRowContext(
		ctx,
		query,
		user.Email,
		user.PasswordHash,
		user.FullName,
		user.Role,
	).Scan(
		&created.ID,
		&created.Email,
		&created.FullName,
		&created.Role,
	)

	if err != nil {
		return nil, err
	}

	return &created, nil
}

func (r *repository) GetUserByID(ctx context.Context, id int) (*models.User, error) {
	query := `
		SELECT id, email, password_hash, full_name, role
		FROM users
		WHERE id = $1
	`

	var user models.User
	err := r.db.GetContext(ctx, &user, query, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *repository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `
		SELECT id, email, password_hash, full_name, role
		FROM users
		WHERE email = $1
	`

	var user models.User
	err := r.db.GetContext(ctx, &user, query, email)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *repository) UpdateUser(ctx context.Context, id int, fullName string, role models.Role) (*models.User, error) {
	query := `
		UPDATE users
		SET full_name = $1, role = $2
		WHERE id = $3
		RETURNING id, email, full_name, role
	`

	var user models.User
	err := r.db.QueryRowContext(ctx, query, fullName, role, id).Scan(
		&user.ID,
		&user.Email,
		&user.FullName,
		&user.Role,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *repository) DeleteUserByID(ctx context.Context, id int) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM users WHERE id = $1", id)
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

//Events

var (
	ErrAlreadyMarked = errors.New("attendance already marked for this student")
	ErrInvalidRef    = errors.New("referenced entity does not exist")
)

func (r *repository) CreateEvent(ctx context.Context, e *models.Event) (*models.Event, error) {
	query := `
		INSERT INTO events (subject_id, group_id, teacher_id, classroom_id, start_time, end_time, qr_secret)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, subject_id, group_id, teacher_id, classroom_id, start_time, end_time, qr_secret
	`

	var created models.Event
	err := r.db.QueryRowContext(
		ctx, query,
		e.SubjectID, e.GroupID, e.TeacherID, e.ClassroomID, e.StartTime, e.EndTime, e.QRSecret,
	).Scan(
		&created.ID, &created.SubjectID, &created.GroupID, &created.TeacherID,
		&created.ClassroomID, &created.StartTime, &created.EndTime, &created.QRSecret,
	)

	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23503" {
			return nil, ErrInvalidRef
		}
		return nil, err
	}

	return &created, nil
}

func (r *repository) GetEventByID(ctx context.Context, id int) (*models.Event, error) {
	query := `SELECT * FROM events WHERE id = $1`

	var event models.Event
	err := r.db.GetContext(ctx, &event, query, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &event, err
}

func (r *repository) GetEventByQRSecret(ctx context.Context, secret uuid.UUID) (*models.Event, error) {
	query := `SELECT * FROM events WHERE qr_secret = $1`

	var event models.Event
	err := r.db.GetContext(ctx, &event, query, secret)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &event, err
}

func (r *repository) UpdateEventQRSecret(ctx context.Context, id int, newSecret uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `UPDATE events SET qr_secret = $1 WHERE id = $2`, newSecret, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *repository) CreateAttendance(ctx context.Context, rec *models.AttendanceRecord) (*models.AttendanceRecord, error) {
	query := `
		INSERT INTO attendance_records (event_id, student_id, marked_at, marked_by)
		VALUES ($1, $2, $3, $4)
		RETURNING id, event_id, student_id, marked_at, marked_by
	`

	var created models.AttendanceRecord
	err := r.db.QueryRowContext(
		ctx, query,
		rec.EventID, rec.StudentID, rec.MarkedAt, rec.MarkedBy,
	).Scan(
		&created.ID, &created.EventID, &created.StudentID, &created.MarkedAt, &created.MarkedBy,
	)

	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) {
			switch pqErr.Code {
			case "23505":
				return nil, ErrAlreadyMarked
			case "23503":
				return nil, ErrInvalidRef
			}
		}
		return nil, err
	}

	return &created, nil
}

func (r *repository) ListAttendanceByEvent(ctx context.Context, eventID int) ([]*models.AttendanceRecord, error) {
	query := `SELECT * FROM attendance_records WHERE event_id = $1 ORDER BY marked_at ASC`

	var records []*models.AttendanceRecord
	err := r.db.SelectContext(ctx, &records, query, eventID)
	return records, err
}
