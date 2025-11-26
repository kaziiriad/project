package main

import (
	"project/api"
	"project/core"

	"github.com/gin-gonic/gin"
)

func main() {
	core.ConnectDB()

	router := gin.Default()
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	router.GET("/professors/:id/schedule", api.GetProfessorScheduleHandler)
	router.PATCH("/slots/:id/reschedule", api.RescheduleHandler)

	router.Run() // listens on 0.0.0.0:8080 by default
}