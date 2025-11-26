package services

import (
	"project/core"
	"project/models"
)

// GetProfessorSchedule retrieves all slots for a given professor.
func GetProfessorSchedule(professorID int) ([]models.Slot, error) {
	rows, err := core.DB.Query("SELECT id, room_no, course_code, professor_id, student_count, start_time, end_time FROM slots WHERE professor_id = $1", professorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var slots []models.Slot
	for rows.Next() {
		var slot models.Slot
		if err := rows.Scan(&slot.ID, &slot.RoomNo, &slot.CourseCode, &slot.ProfessorID, &slot.StudentCount, &slot.StartTime, &slot.EndTime); err != nil {
			return nil, err
		}
		slots = append(slots, slot)
	}

	return slots, nil
}
