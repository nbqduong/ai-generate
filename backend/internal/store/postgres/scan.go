package postgres

import (
	"errors"

	"udemy-marketplace/backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

type rowScanner interface {
	Scan(...any) error
}

func scanUser(row rowScanner) (domain.User, bool, error) {
	var user domain.User
	err := row.Scan(&user.ID, &user.Email, &user.Password, &user.FullName, &user.Role, &user.CreatedAt)
	if err != nil {
		if isNoRows(err) {
			return domain.User{}, false, nil
		}
		return domain.User{}, false, err
	}
	return user, true, nil
}

func scanCourse(row rowScanner) (domain.Course, bool, error) {
	var course domain.Course
	err := row.Scan(
		&course.ID,
		&course.Slug,
		&course.Title,
		&course.Subtitle,
		&course.Description,
		&course.PriceCents,
		&course.InstructorID,
		&course.Published,
		&course.CreatedAt,
	)
	if err != nil {
		if isNoRows(err) {
			return domain.Course{}, false, nil
		}
		return domain.Course{}, false, err
	}
	return course, true, nil
}

func isNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

