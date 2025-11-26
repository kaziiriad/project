package api

import (
	"net/http"
	"project/services"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type RescheduleRequest struct {
	RoomNo    string    `json:"room_no"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
}

func RescheduleHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid slot ID"})
		return
	}

	var req RescheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	success, err := services.RescheduleSlot(id, req.RoomNo, req.StartTime, req.EndTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if !success {
		c.JSON(http.StatusConflict, gin.H{"error": "Rescheduling failed due to conflicts"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Slot rescheduled successfully"})
}