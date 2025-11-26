package services

import (
	"database/sql"
	"fmt"
	"project/core"
	"time"
)

// RescheduleSlot attempts to reschedule a course slot.
// It returns a boolean indicating success and an error if one occurred.
func RescheduleSlot(slotID int, newRoomNo string, newStartTime time.Time, newEndTime time.Time) (bool, error) {
	tx, err := core.DB.Begin()
	if err != nil {
		return false, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback() // Rollback on any error.

	// Step 1: Check for room availability (no overlapping slots in the same room)
	var conflictID int
	err = tx.QueryRow(`
		SELECT id FROM slots
		WHERE room_no = $1
		AND id != $2
		AND (start_time, end_time) OVERLAPS ($3, $4)
	`, newRoomNo, slotID, newStartTime, newEndTime).Scan(&conflictID)

	if err != sql.ErrNoRows {
		if err == nil {
			return false, fmt.Errorf("room conflict with existing slot %d", conflictID)
		}
		return false, fmt.Errorf("failed to check for room conflicts: %w", err)
	}

	// Step 2: Get professor_id and course_code from the original slot
	var professorID int
	var courseCode string
	err = tx.QueryRow(`SELECT professor_id, course_code FROM slots WHERE id = $1`, slotID).Scan(&professorID, &courseCode)
	if err != nil {
		return false, fmt.Errorf("failed to get professor and course from slot: %w", err)
	}

	// Step 3: Check for professor conflicts
	err = tx.QueryRow(`
		SELECT id FROM slots
		WHERE professor_id = $1
		AND id != $2
		AND (start_time, end_time) OVERLAPS ($3, $4)
	`, professorID, slotID, newStartTime, newEndTime).Scan(&conflictID)

	if err != sql.ErrNoRows {
		if err == nil {
			return false, fmt.Errorf("professor conflict with existing slot %d", conflictID)
		}
		return false, fmt.Errorf("failed to check for professor conflicts: %w", err)
	}

	// Step 4: Check for student conflicts
	// This is a more complex query. We need to find all students in the course
	// and check if any of them have a conflicting slot.
	// NOTE: This could be slow if there are many students.
	rows, err := tx.Query(`
		SELECT s.id
		FROM slots s
		JOIN enrollments e ON e.course_code = s.course_code
		WHERE e.student_id IN (
			SELECT student_id FROM enrollments WHERE course_code = $1
		) AND s.id != $2 AND (s.start_time, s.end_time) OVERLAPS ($3, $4)
	`, courseCode, slotID, newStartTime, newEndTime)
	if err != nil {
		return false, fmt.Errorf("failed to query for student conflicts: %w", err)
	}
	defer rows.Close()

	if rows.Next() {
		var conflictingSlotID int
		rows.Scan(&conflictingSlotID)
		return false, fmt.Errorf("student conflict with existing slot %d", conflictingSlotID)
	}

	// Step 5: All checks passed, update the slot
	_, err = tx.Exec(`
		UPDATE slots
		SET room_no = $1, start_time = $2, end_time = $3
		WHERE id = $4
	`, newRoomNo, newStartTime, newEndTime, slotID)
	if err != nil {
		return false, fmt.Errorf("failed to update slot: %w", err)
	}

	// Step 6: Commit the transaction
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return true, nil
}