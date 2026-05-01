package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"task-manager/internal/handler"
	"task-manager/internal/repository"
	"task-manager/internal/service"
)

func setup() *gin.Engine {
	repo := repository.NewMemoryRepo()
	svc := service.NewTaskService(repo)
	h := handler.NewTaskHandler(svc)

	r := gin.Default()
	r.POST("/tasks", h.Create)
	r.GET("/tasks/:id", h.Get)
	r.PUT("/tasks/:id", h.Update)
	r.DELETE("/tasks/:id", h.Delete)
	r.GET("/tasks", h.List)

	return r
}

func TestFullFlow(t *testing.T) {
	r := setup()

	// CREATE
	body := `{"title":"Task","due_date":"2026-12-01T00:00:00Z"}`
	req, _ := http.NewRequest("POST", "/tasks", bytes.NewBuffer([]byte(body)))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, 201, w.Code)

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	id := resp["id"].(string)

	// GET
	req2, _ := http.NewRequest("GET", "/tasks/"+id, nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	assert.Equal(t, 200, w2.Code)

	// UPDATE
	req3, _ := http.NewRequest("PUT", "/tasks/"+id, bytes.NewBuffer([]byte(`{"status":"DONE"}`)))
	req3.Header.Set("Content-Type", "application/json")

	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)

	assert.Equal(t, 200, w3.Code)

	// DELETE
	req4, _ := http.NewRequest("DELETE", "/tasks/"+id, nil)
	w4 := httptest.NewRecorder()
	r.ServeHTTP(w4, req4)

	assert.Equal(t, 204, w4.Code)
}