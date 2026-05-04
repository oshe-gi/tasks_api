package server

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"tasks_api/run"
	"tasks_api/scheduler"
	"tasks_api/store"
	"tasks_api/task"
)

type createRunRequest struct {
	Scenario       string `json:"scenario"`
	Count          int    `json:"count"`
	Seed           int64  `json:"seed"`
	MaxConcurrency int    `json:"max_concurrency"`
}

func New(s *store.Store, sched *scheduler.Scheduler) *gin.Engine {
	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "PONG")
	})

	r.POST("/runs", func(c *gin.Context) {
		var req createRunRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		id := s.NextRunID()
		rn := run.New(id, req.Scenario, req.Seed, req.Count, req.MaxConcurrency)

		tasks := make([]*task.Task, 0, req.Count)
		rn.TaskIDs = make([]string, 0, req.Count)
		for i := 0; i < req.Count; i++ {
			tid := fmt.Sprintf("%s-%d", id, i)
			// child seed: run seed + index. Deterministic per (run seed, index).
			t := task.New(tid, req.Seed+int64(i))
			tasks = append(tasks, t)
			rn.TaskIDs = append(rn.TaskIDs, tid)
		}
		s.CreateRun(rn, tasks)
		sched.Start(context.Background(), id)

		c.JSON(http.StatusAccepted, gin.H{
			"run_id": id,
			"status": string(rn.Status),
		})
	})

	r.GET("/runs/:id", func(c *gin.Context) {
		rn := s.GetRun(c.Param("id"))
		if rn == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "run not found"})
			return
		}
		c.JSON(http.StatusOK, rn)
	})

	r.GET("/runs/:id/tasks", func(c *gin.Context) {
		if s.GetRun(c.Param("id")) == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "run not found"})
			return
		}
		c.JSON(http.StatusOK, s.TasksByRun(c.Param("id")))
	})

	return r
}
