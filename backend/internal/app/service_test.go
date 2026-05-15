package app

import (
	"context"
	"testing"

	"udemy-marketplace/backend/internal/domain"
	"udemy-marketplace/backend/internal/payment"
	"udemy-marketplace/backend/internal/store/memory"
)

func TestRegisterAndLogin(t *testing.T) {
	svc := NewService(memory.New(), payment.NewMockProvider())

	created, err := svc.Register(context.Background(), RegisterInput{
		Email:    "student@example.com",
		Password: "123456",
		FullName: "Student",
		Role:     domain.RoleStudent,
	})
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expected id to be generated")
	}

	loggedIn, err := svc.Login(context.Background(), "student@example.com", "123456")
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if loggedIn.Email != created.Email {
		t.Fatalf("expected same email, got %s", loggedIn.Email)
	}
}

func TestCreateCourseAndCheckout(t *testing.T) {
	svc := NewService(memory.New(), payment.NewMockProvider())
	ctx := context.Background()

	instructor, err := svc.Register(ctx, RegisterInput{
		Email:    "instructor@example.com",
		Password: "123456",
		FullName: "Instructor",
		Role:     domain.RoleInstructor,
	})
	if err != nil {
		t.Fatalf("register instructor failed: %v", err)
	}
	student, err := svc.Register(ctx, RegisterInput{
		Email:    "student@example.com",
		Password: "123456",
		FullName: "Student",
		Role:     domain.RoleStudent,
	})
	if err != nil {
		t.Fatalf("register student failed: %v", err)
	}

	course, err := svc.CreateCourse(ctx, CreateCourseInput{
		InstructorID: instructor.ID,
		Title:        "Go for Marketplace APIs",
		PriceCents:   2000,
		Published:    true,
	})
	if err != nil {
		t.Fatalf("create course failed: %v", err)
	}

	session, err := svc.StartCheckout(ctx, StartCheckoutInput{
		UserID:   student.ID,
		CourseID: course.ID,
	})
	if err != nil {
		t.Fatalf("start checkout failed: %v", err)
	}
	if session.ID == "" {
		t.Fatal("expected checkout session id")
	}
}

