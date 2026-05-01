package main

import (
	"task-manager/internal/handler"
	"task-manager/internal/repository"
	"task-manager/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	repo := repository.NewMemoryRepo()
	service := service.NewTaskService(repo)
	handler := handler.NewTaskHandler(service)

	r := gin.Default()

	r.POST("/tasks", handler.Create)
	r.GET("/tasks", handler.List)
	r.GET("/tasks/:id", handler.Get)
	r.DELETE("/tasks/:id", handler.Delete)

	r.PUT("/tasks/:id", handler.Update)

	r.Run(":8080")
}