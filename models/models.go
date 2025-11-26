package models

import (
	"time"
)

// Professor represents a professor in the system.
type Professor struct {
	ID         int    `json:"id" db:"id"`
	Name       string `json:"name" db:"name"`
	Department string `json:"department" db:"department"`
	Email      string `json:"email" db:"email"`
}

// Student represents a student in the system.
type Student struct {
	ID         int    `json:"id" db:"id"`
	Name       string `json:"name" db:"name"`
	Department string `json:"department" db:"department"`
	Email      string `json:"email" db:"email"`
}

// Course represents a course in the system.
type Course struct {
	Code       string `json:"code" db:"code"`
	Name       string `json:"name" db:"name"`
	Department string `json:"department" db:"department"`
}

// Room represents a room in the system.
type Room struct {
	RoomNo      string `json:"room_no" db:"room_no"`
	Capacity    int    `json:"capacity" db:"capacity"`
	HasProjector bool   `json:"has_projector" db:"has_projector"`
}

// Enrollment represents a student's enrollment in a course.
type Enrollment struct {
	ID         int       `json:"id" db:"id"`
	StudentID  int       `json:"student_id" db:"student_id"`
	CourseCode string    `json:"course_code" db:"course_code"`
	EnrolledAt time.Time `json:"enrolled_at" db:"enrolled_at"`
}

// Slot represents a time slot for a course in a room with a professor.
type Slot struct {
	ID          int       `json:"id" db:"id"`
	RoomNo      string    `json:"room_no" db:"room_no"`
	CourseCode  string    `json:"course_code" db:"course_code"`
	ProfessorID int       `json:"professor_id" db:"professor_id"`
	StudentCount int       `json:"student_count" db:"student_count"`
	StartTime   time.Time `json:"start_time" db:"start_time"`
	EndTime     time.Time `json:"end_time" db:"end_time"`
}
