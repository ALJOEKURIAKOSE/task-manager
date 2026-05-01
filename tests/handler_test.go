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

func setupRouter() *gin.Engine {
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


func TestCreate_InvalidInput(t *testing.T) {
	r := setupRouter()

	body := `{"due_date":"2026-12-01T00:00:00Z"}`

	req, _ := http.NewRequest("POST", "/tasks", bytes.NewBuffer([]byte(body)))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}


func TestCreate_PastDate(t *testing.T) {
	r := setupRouter()

	body := `{"title":"Task","due_date":"2020-01-01T00:00:00Z"}`

	req, _ := http.NewRequest("POST", "/tasks", bytes.NewBuffer([]byte(body)))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGet_NotFound(t *testing.T) {
	r := setupRouter()

	req, _ := http.NewRequest("GET", "/tasks/invalid-id", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestUpdate_NotFound(t *testing.T) {
	r := setupRouter()

	body := `{"title":"Updated"}`

	req, _ := http.NewRequest("PUT", "/tasks/invalid-id", bytes.NewBuffer([]byte(body)))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestDelete_NotFound(t *testing.T) {
	r := setupRouter()

	req, _ := http.NewRequest("DELETE", "/tasks/invalid-id", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestUpdate_InvalidStatus(t *testing.T) {
	r := setupRouter()

	// create first
	body := `{"title":"Task","due_date":"2026-12-01T00:00:00Z"}`
	req, _ := http.NewRequest("POST", "/tasks", bytes.NewBuffer([]byte(body)))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	id := resp["id"].(string)

	// invalid update
	req2, _ := http.NewRequest("PUT", "/tasks/"+id,
		bytes.NewBuffer([]byte(`{"status":"INVALID"}`)))
	req2.Header.Set("Content-Type", "application/json")

	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	assert.NotEqual(t, http.StatusOK, w2.Code)
}

