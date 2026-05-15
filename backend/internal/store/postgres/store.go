package postgres

import (
	"context"

	"udemy-marketplace/backend/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
}

func New(ctx context.Context, dsn string) (*Store, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() {
	s.pool.Close()
}

func (s *Store) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO users (id, email, password, full_name, role, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, user.ID, user.Email, user.Password, user.FullName, user.Role, user.CreatedAt)
	return user, err
}

func (s *Store) FindUserByEmail(ctx context.Context, email string) (domain.User, bool, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT id, email, password, full_name, role, created_at
		FROM users
		WHERE email = $1
	`, email)
	return scanUser(row)
}

func (s *Store) FindUserByID(ctx context.Context, id string) (domain.User, bool, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT id, email, password, full_name, role, created_at
		FROM users
		WHERE id = $1
	`, id)
	return scanUser(row)
}

func (s *Store) CreateCourse(ctx context.Context, course domain.Course) (domain.Course, error) {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO courses (id, slug, title, subtitle, description, price_cents, instructor_id, published, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, course.ID, course.Slug, course.Title, course.Subtitle, course.Description, course.PriceCents, course.InstructorID, course.Published, course.CreatedAt)
	return course, err
}

func (s *Store) ListPublishedCourses(ctx context.Context) ([]domain.Course, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, slug, title, subtitle, description, price_cents, instructor_id, published, created_at
		FROM courses
		WHERE published = TRUE
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.Course{}
	for rows.Next() {
		var course domain.Course
		if err := rows.Scan(
			&course.ID,
			&course.Slug,
			&course.Title,
			&course.Subtitle,
			&course.Description,
			&course.PriceCents,
			&course.InstructorID,
			&course.Published,
			&course.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, course)
	}
	return out, rows.Err()
}

func (s *Store) FindCourseBySlug(ctx context.Context, slug string) (domain.Course, bool, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT id, slug, title, subtitle, description, price_cents, instructor_id, published, created_at
		FROM courses
		WHERE slug = $1
	`, slug)
	return scanCourse(row)
}

func (s *Store) FindCourseByID(ctx context.Context, id string) (domain.Course, bool, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT id, slug, title, subtitle, description, price_cents, instructor_id, published, created_at
		FROM courses
		WHERE id = $1
	`, id)
	return scanCourse(row)
}

func (s *Store) CreateEnrollment(ctx context.Context, enrollment domain.Enrollment) (domain.Enrollment, error) {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO enrollments (id, user_id, course_id, created_at)
		VALUES ($1, $2, $3, $4)
	`, enrollment.ID, enrollment.UserID, enrollment.CourseID, enrollment.CreatedAt)
	return enrollment, err
}

func (s *Store) ListEnrollmentsByUser(ctx context.Context, userID string) ([]domain.Enrollment, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, user_id, course_id, created_at
		FROM enrollments
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.Enrollment{}
	for rows.Next() {
		var enrollment domain.Enrollment
		if err := rows.Scan(&enrollment.ID, &enrollment.UserID, &enrollment.CourseID, &enrollment.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, enrollment)
	}
	return out, rows.Err()
}

func (s *Store) FindEnrollment(ctx context.Context, userID, courseID string) (domain.Enrollment, bool, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT id, user_id, course_id, created_at
		FROM enrollments
		WHERE user_id = $1 AND course_id = $2
	`, userID, courseID)
	var enrollment domain.Enrollment
	err := row.Scan(&enrollment.ID, &enrollment.UserID, &enrollment.CourseID, &enrollment.CreatedAt)
	if err != nil {
		if isNoRows(err) {
			return domain.Enrollment{}, false, nil
		}
		return domain.Enrollment{}, false, err
	}
	return enrollment, true, nil
}

