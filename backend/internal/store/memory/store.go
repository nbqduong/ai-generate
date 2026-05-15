package memory

import (
	"context"
	"sync"

	"udemy-marketplace/backend/internal/domain"
)

type Store struct {
	mu          sync.RWMutex
	users       map[string]domain.User
	userByEmail map[string]string
	courses     map[string]domain.Course
	courseBySlug map[string]string
	enrollments map[string]domain.Enrollment
}

func New() *Store {
	return &Store{
		users:        make(map[string]domain.User),
		userByEmail:  make(map[string]string),
		courses:      make(map[string]domain.Course),
		courseBySlug: make(map[string]string),
		enrollments:  make(map[string]domain.Enrollment),
	}
}

func (s *Store) CreateUser(_ context.Context, user domain.User) (domain.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.users[user.ID] = user
	s.userByEmail[user.Email] = user.ID
	return user, nil
}

func (s *Store) FindUserByEmail(_ context.Context, email string) (domain.User, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.userByEmail[email]
	if !ok {
		return domain.User{}, false, nil
	}
	user, ok := s.users[id]
	return user, ok, nil
}

func (s *Store) FindUserByID(_ context.Context, id string) (domain.User, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	user, ok := s.users[id]
	return user, ok, nil
}

func (s *Store) CreateCourse(_ context.Context, course domain.Course) (domain.Course, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.courses[course.ID] = course
	s.courseBySlug[course.Slug] = course.ID
	return course, nil
}

func (s *Store) ListPublishedCourses(_ context.Context) ([]domain.Course, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.Course, 0, len(s.courses))
	for _, course := range s.courses {
		if course.Published {
			out = append(out, course)
		}
	}
	return out, nil
}

func (s *Store) FindCourseBySlug(_ context.Context, slug string) (domain.Course, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.courseBySlug[slug]
	if !ok {
		return domain.Course{}, false, nil
	}
	course, ok := s.courses[id]
	return course, ok, nil
}

func (s *Store) FindCourseByID(_ context.Context, id string) (domain.Course, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	course, ok := s.courses[id]
	return course, ok, nil
}

func (s *Store) CreateEnrollment(_ context.Context, enrollment domain.Enrollment) (domain.Enrollment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.enrollments[enrollmentKey(enrollment.UserID, enrollment.CourseID)] = enrollment
	return enrollment, nil
}

func (s *Store) ListEnrollmentsByUser(_ context.Context, userID string) ([]domain.Enrollment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.Enrollment{}
	for _, enrollment := range s.enrollments {
		if enrollment.UserID == userID {
			out = append(out, enrollment)
		}
	}
	return out, nil
}

func (s *Store) FindEnrollment(_ context.Context, userID, courseID string) (domain.Enrollment, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	enrollment, ok := s.enrollments[enrollmentKey(userID, courseID)]
	return enrollment, ok, nil
}

func enrollmentKey(userID, courseID string) string {
	return userID + ":" + courseID
}

