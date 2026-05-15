package app

import (
	"context"

	"udemy-marketplace/backend/internal/domain"
)

type UserStore interface {
	CreateUser(context.Context, domain.User) (domain.User, error)
	FindUserByEmail(context.Context, string) (domain.User, bool, error)
	FindUserByID(context.Context, string) (domain.User, bool, error)
}

type CourseStore interface {
	CreateCourse(context.Context, domain.Course) (domain.Course, error)
	ListPublishedCourses(context.Context) ([]domain.Course, error)
	FindCourseBySlug(context.Context, string) (domain.Course, bool, error)
	FindCourseByID(context.Context, string) (domain.Course, bool, error)
}

type EnrollmentStore interface {
	CreateEnrollment(context.Context, domain.Enrollment) (domain.Enrollment, error)
	ListEnrollmentsByUser(context.Context, string) ([]domain.Enrollment, error)
	FindEnrollment(context.Context, string, string) (domain.Enrollment, bool, error)
}

type Stores interface {
	UserStore
	CourseStore
	EnrollmentStore
}

