package tests

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"task-manager/internal/handler"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestHandler_Create_Unit(t *testing.T) {
	mockService := &MockService{}
	h := handler.NewTaskHandler(mockService)

	r := gin.Default()
	r.POST("/tasks", h.Create)

	body := `{"title":"Test","due_date":"2026-12-01T00:00:00Z"}`

	req, _ := http.NewRequest("POST", "/tasks", bytes.NewBuffer([]byte(body)))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, 201, w.Code)
}