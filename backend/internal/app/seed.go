package app

import (
	"context"

	"udemy-marketplace/backend/internal/domain"
)

func SeedDemoData(ctx context.Context, service *Service) error {
	instructor, err := service.Register(ctx, RegisterInput{
		Email:    "instructor@example.com",
		Password: "password",
		FullName: "Demo Instructor",
		Role:     domain.RoleInstructor,
	})
	if err != nil && err != ErrEmailExists {
		return err
	}
	if err == ErrEmailExists {
		instructor, _, err = service.store.FindUserByEmail(ctx, "instructor@example.com")
		if err != nil {
			return err
		}
	}

	courses, err := service.ListPublishedCourses(ctx)
	if err != nil {
		return err
	}
	for _, course := range courses {
		if course.InstructorID == instructor.ID && course.Title == "Build Modern Web Apps with Nuxt and Go" {
			return nil
		}
	}

	_, err = service.CreateCourse(ctx, CreateCourseInput{
		InstructorID: instructor.ID,
		Title:        "Build Modern Web Apps with Nuxt and Go",
		Subtitle:     "A practical full-stack course for marketplace builders.",
		Description:  "Learn how to design, ship, and operate a production-oriented learning product.",
		PriceCents:   4999,
		Published:    true,
	})
	return err
}
