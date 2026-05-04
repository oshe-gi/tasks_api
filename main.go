package main

import (
	"tasks_api/scheduler"
	"tasks_api/server"
	"tasks_api/store"
)

func main() {
	s := store.New()
	sched := scheduler.New(s)
	r := server.New(s, sched)
	r.Run(":8080")
}
