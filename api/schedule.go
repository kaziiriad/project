package api

import (
	"net/http"
	"project/services"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetProfessorScheduleHandler handles the request to get a professor's schedule.
func GetProfessorScheduleHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid professor ID"})
		return
	}

	schedule, err := services.GetProfessorSchedule(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve schedule"})
		return
	}

	c.JSON(http.StatusOK, schedule)
}
