package main

import "tasks_api/server"

func main() {
	r := server.New()
	r.Run(":8080")
}
