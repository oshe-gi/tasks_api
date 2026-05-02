package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Task struct {
	ID string `json:"id"`
}

type Run struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Tasks  []Task `json:"tasks"`
}

func New() *gin.Engine {
	store := NewStore()
	_ = store

	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "PONG")
	})

	r.POST("/runs", func(c *gin.Context) {
		c.JSON(http.StatusAccepted, gin.H{
			"run_id": "",
			"status": "queued",
		})
	})

	r.GET("/runs/:id", func(c *gin.Context) {
		c.JSON(http.StatusOK, Run{ID: c.Param("id")})
	})

	r.GET("/runs/:id/tasks", func(c *gin.Context) {
		c.JSON(http.StatusOK, []Task{})
	})

	return r
}
