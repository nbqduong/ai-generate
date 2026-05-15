package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"udemy-marketplace/backend/internal/domain"
	"udemy-marketplace/backend/internal/payment"
)

var (
	ErrEmailExists      = errors.New("email already exists")
	ErrInvalidLogin     = errors.New("invalid email or password")
	ErrCourseNotFound   = errors.New("course not found")
	ErrAlreadyEnrolled  = errors.New("already enrolled")
	ErrUserNotFound     = errors.New("user not found")
	ErrCourseUnpublished = errors.New("course is not published")
)

type Service struct {
	store    Stores
	payment  payment.Provider
	idSource func() string
	clock    func() time.Time
}

func NewService(store Stores, paymentProvider payment.Provider) *Service {
	return &Service{
		store:    store,
		payment:  paymentProvider,
		idSource: defaultID,
		clock:    time.Now,
	}
}

type RegisterInput struct {
	Email    string
	Password string
	FullName string
	Role     domain.Role
}

func (s *Service) Register(ctx context.Context, in RegisterInput) (domain.User, error) {
	email := strings.TrimSpace(strings.ToLower(in.Email))
	if email == "" || in.Password == "" || strings.TrimSpace(in.FullName) == "" {
		return domain.User{}, errors.New("email, password and full_name are required")
	}

	if in.Role != domain.RoleStudent && in.Role != domain.RoleInstructor {
		in.Role = domain.RoleStudent
	}

	_, found, err := s.store.FindUserByEmail(ctx, email)
	if err != nil {
		return domain.User{}, err
	}
	if found {
		return domain.User{}, ErrEmailExists
	}

	return s.store.CreateUser(ctx, domain.User{
		ID:        s.idSource(),
		Email:     email,
		Password:  in.Password,
		FullName:  strings.TrimSpace(in.FullName),
		Role:      in.Role,
		CreatedAt: s.clock().UTC(),
	})
}

func (s *Service) Login(ctx context.Context, email, password string) (domain.User, error) {
	user, found, err := s.store.FindUserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		return domain.User{}, err
	}
	if !found || user.Password != password {
		return domain.User{}, ErrInvalidLogin
	}
	return user, nil
}

type CreateCourseInput struct {
	InstructorID string
	Title        string
	Subtitle     string
	Description  string
	PriceCents   int
	Published    bool
}

func (s *Service) CreateCourse(ctx context.Context, in CreateCourseInput) (domain.Course, error) {
	instructor, found, err := s.store.FindUserByID(ctx, in.InstructorID)
	if err != nil {
		return domain.Course{}, err
	}
	if !found {
		return domain.Course{}, ErrUserNotFound
	}
	if instructor.Role != domain.RoleInstructor {
		return domain.Course{}, errors.New("only instructor can create courses")
	}
	if strings.TrimSpace(in.Title) == "" {
		return domain.Course{}, errors.New("title is required")
	}
	if in.PriceCents < 0 {
		in.PriceCents = 0
	}

	slug := toSlug(in.Title)
	return s.store.CreateCourse(ctx, domain.Course{
		ID:           s.idSource(),
		Slug:         fmt.Sprintf("%s-%s", slug, s.idSource()[:6]),
		Title:        strings.TrimSpace(in.Title),
		Subtitle:     strings.TrimSpace(in.Subtitle),
		Description:  strings.TrimSpace(in.Description),
		PriceCents:   in.PriceCents,
		InstructorID: in.InstructorID,
		Published:    in.Published,
		CreatedAt:    s.clock().UTC(),
	})
}

func (s *Service) ListPublishedCourses(ctx context.Context) ([]domain.Course, error) {
	return s.store.ListPublishedCourses(ctx)
}

func (s *Service) GetCourseBySlug(ctx context.Context, slug string) (domain.Course, error) {
	course, found, err := s.store.FindCourseBySlug(ctx, slug)
	if err != nil {
		return domain.Course{}, err
	}
	if !found {
		return domain.Course{}, ErrCourseNotFound
	}
	return course, nil
}

type StartCheckoutInput struct {
	UserID   string
	CourseID string
}

func (s *Service) StartCheckout(ctx context.Context, in StartCheckoutInput) (payment.CheckoutSessionResponse, error) {
	_, found, err := s.store.FindUserByID(ctx, in.UserID)
	if err != nil {
		return payment.CheckoutSessionResponse{}, err
	}
	if !found {
		return payment.CheckoutSessionResponse{}, ErrUserNotFound
	}

	course, found, err := s.store.FindCourseByID(ctx, in.CourseID)
	if err != nil {
		return payment.CheckoutSessionResponse{}, err
	}
	if !found {
		return payment.CheckoutSessionResponse{}, ErrCourseNotFound
	}
	if !course.Published {
		return payment.CheckoutSessionResponse{}, ErrCourseUnpublished
	}

	if _, ok, err := s.store.FindEnrollment(ctx, in.UserID, in.CourseID); err != nil {
		return payment.CheckoutSessionResponse{}, err
	} else if ok {
		return payment.CheckoutSessionResponse{}, ErrAlreadyEnrolled
	}

	return s.payment.CreateCheckoutSession(ctx, payment.CheckoutSessionRequest{
		UserID:   in.UserID,
		CourseID: in.CourseID,
	})
}

func (s *Service) ConfirmEnrollment(ctx context.Context, userID, courseID string) (domain.Enrollment, error) {
	if _, ok, err := s.store.FindEnrollment(ctx, userID, courseID); err != nil {
		return domain.Enrollment{}, err
	} else if ok {
		return domain.Enrollment{}, ErrAlreadyEnrolled
	}

	return s.store.CreateEnrollment(ctx, domain.Enrollment{
		ID:        s.idSource(),
		UserID:    userID,
		CourseID:  courseID,
		CreatedAt: s.clock().UTC(),
	})
}

func (s *Service) ListMyEnrollments(ctx context.Context, userID string) ([]domain.Enrollment, error) {
	return s.store.ListEnrollmentsByUser(ctx, userID)
}

