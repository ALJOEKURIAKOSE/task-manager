package handler

import (
	"errors"
	"strconv"
	"time"

	"task-manager/internal/domain"
	"task-manager/internal/service"

	"github.com/gin-gonic/gin"
)


type TaskHandler struct {
	s service.TaskServiceInterface
}

func NewTaskHandler(s service.TaskServiceInterface) *TaskHandler {
	return &TaskHandler{s: s}
}

func (h *TaskHandler) Create(c *gin.Context) {
	var req struct {
		Title       string    `json:"title"`
		Description string    `json:"description"`
		Status      string `json:"status"`  
		DueDate     time.Time `json:"due_date"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, err.Error())
		return
	}

	task, err := h.s.Create(req.Title, req.Description, req.Status, req.DueDate)
	if err != nil {
		c.JSON(400, err.Error())
		return
	}

	c.JSON(201, task)
}

func (h *TaskHandler) Get(c *gin.Context) {
	task, err := h.s.Get(c.Param("id"))
	if err != nil {
		c.JSON(404, "not found")
		return
	}
	c.JSON(200, task)
}

func (h *TaskHandler) Delete(c *gin.Context) {
	err := h.s.Delete(c.Param("id"))
	if err != nil {
		c.JSON(404, "not found")
		return
	}
	c.Status(204)
}

func (h *TaskHandler) List(c *gin.Context) {
	status := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	tasks, _ := h.s.List(status, page, limit)
	c.JSON(200, tasks)
}

func (h *TaskHandler) Update(c *gin.Context) {
	id := c.Param("id")

	var req struct {
		Title       string     `json:"title"`
		Description string     `json:"description"`
		Status      string     `json:"status"`
		DueDate     *time.Time `json:"due_date"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, err.Error())
		return
	}

	task, err := h.s.UpdateByID(id, req.Title, req.Description, req.Status, req.DueDate)

	
	if err != nil {
	if errors.Is(err, domain.ErrNotFound) {
		c.JSON(404, err.Error())
	} else {
		c.JSON(400, err.Error())
	}
	return
}

	c.JSON(200, task)
}