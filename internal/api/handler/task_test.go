package handler_test

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/FallPrediction/task-crud/internal/api/handler"
	"github.com/FallPrediction/task-crud/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockTaskRepository struct {
	mock.Mock
}

func (m *mockTaskRepository) List(c *gin.Context, request domain.ListRequest) ([]*domain.Task, error) {
	args := m.Called(c, request)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Task), args.Error(1)
}

func (m *mockTaskRepository) Create(c *gin.Context, request domain.UpsertTaskRequest) (*domain.Task, error) {
	args := m.Called(c, request)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Task), args.Error(1)
}

func (m *mockTaskRepository) Update(c *gin.Context, id string, request domain.UpsertTaskRequest) error {
	args := m.Called(c, id, request)
	return args.Error(0)
}

func (m *mockTaskRepository) Delete(c *gin.Context, id string) error {
	args := m.Called(c, id)
	return args.Error(0)
}

func setupTaskRouter() (*gin.Engine, *mockTaskRepository) {
	gin.SetMode(gin.TestMode)

	mockRepo := new(mockTaskRepository)
	taskHandler := handler.NewTaskHandler(domain.NewTaskService(mockRepo))

	router := gin.New()
	router.GET("/tasks", taskHandler.List)
	router.POST("/tasks", taskHandler.Create)
	router.PUT("/tasks/:id", taskHandler.Update)
	router.DELETE("/tasks/:id", taskHandler.Delete)

	return router, mockRepo
}

func TestListTask(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router, mockRepo := setupTaskRouter()
	mockRepo.On("List", mock.Anything, domain.ListRequest{
		CurrentPage: new(int64(1)),
		PerPage:     new(int64(5)),
	}).Return([]*domain.Task{
		{ID: 1, Name: "task1", Status: 0},
		{ID: 2, Name: "task2", Status: 1},
	}, nil)

	w := httptest.NewRecorder()

	req, err := http.NewRequest(http.MethodGet, "/tasks", nil)
	assert.NoError(t, err)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	respBody := struct {
		Message string `json:"message"`
		Data    []struct {
			ID     uint64 `json:"ID"`
			Name   string `json:"Name"`
			Status uint8  `json:"Status"`
		} `json:"data"`
	}{}
	err = json.Unmarshal(w.Body.Bytes(), &respBody)
	assert.NoError(t, err)
	assert.Equal(t, "OK", respBody.Message)
	assert.Equal(t, struct {
		ID     uint64 `json:"ID"`
		Name   string `json:"Name"`
		Status uint8  `json:"Status"`
	}{
		ID:     uint64(1),
		Name:   "task1",
		Status: uint8(0),
	}, respBody.Data[0])
	assert.Equal(t, struct {
		ID     uint64 `json:"ID"`
		Name   string `json:"Name"`
		Status uint8  `json:"Status"`
	}{
		ID:     uint64(2),
		Name:   "task2",
		Status: uint8(1),
	}, respBody.Data[1])

	mockRepo.AssertExpectations(t)
}

func TestCreateTask(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router, mockRepo := setupTaskRouter()
	mockRepo.On("Create", mock.Anything, domain.UpsertTaskRequest{
		Name:   "task1",
		Status: new(uint8(0)),
	}).Return(&domain.Task{
		ID:     1,
		Name:   "task1",
		Status: 0,
	}, nil)

	w := httptest.NewRecorder()
	body, err := json.Marshal(struct {
		Name   string `json:"name"`
		Status uint8  `json:"status"`
	}{
		Name:   "task1",
		Status: uint8(0),
	})
	assert.NoError(t, err)

	req, err := http.NewRequest(http.MethodPost, "/tasks", strings.NewReader(string(body)))
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	respBody := struct {
		Message string `json:"message"`
		Data    struct {
			ID     uint64 `json:"ID"`
			Name   string `json:"Name"`
			Status uint8  `json:"Status"`
		} `json:"data"`
	}{}
	err = json.Unmarshal(w.Body.Bytes(), &respBody)
	assert.NoError(t, err)
	assert.Equal(t, "OK", respBody.Message)
	assert.Equal(t, struct {
		ID     uint64 `json:"ID"`
		Name   string `json:"Name"`
		Status uint8  `json:"Status"`
	}{
		ID:     uint64(1),
		Name:   "task1",
		Status: uint8(0),
	}, respBody.Data)

	mockRepo.AssertExpectations(t)
}

func TestUpdateTask(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router, mockRepo := setupTaskRouter()
	mockRepo.On("Update", mock.Anything, "1", domain.UpsertTaskRequest{
		Name:   "task1",
		Status: new(uint8(0)),
	}).Return(nil)

	w := httptest.NewRecorder()
	body, err := json.Marshal(struct {
		Name   string `json:"name"`
		Status uint8  `json:"status"`
	}{
		Name:   "task1",
		Status: uint8(0),
	})
	assert.NoError(t, err)

	req, err := http.NewRequest(http.MethodPut, "/tasks/1", strings.NewReader(string(body)))
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	respBody := struct {
		Message string `json:"message"`
		Data    any    `json:"data"`
	}{}
	err = json.Unmarshal(w.Body.Bytes(), &respBody)
	assert.NoError(t, err)
	assert.Equal(t, "OK", respBody.Message)
	assert.Nil(t, respBody.Data)

	mockRepo.AssertExpectations(t)
}

func TestUpdateTaskNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router, mockRepo := setupTaskRouter()
	mockRepo.On("Update", mock.Anything, "1", domain.UpsertTaskRequest{
		Name:   "task1",
		Status: new(uint8(0)),
	}).Return(sql.ErrNoRows)

	w := httptest.NewRecorder()
	body, err := json.Marshal(struct {
		Name   string `json:"name"`
		Status uint8  `json:"status"`
	}{
		Name:   "task1",
		Status: uint8(0),
	})
	assert.NoError(t, err)

	req, err := http.NewRequest(http.MethodPut, "/tasks/1", strings.NewReader(string(body)))
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)

	respBody := struct {
		Message string `json:"message"`
		Data    any    `json:"data"`
	}{}
	err = json.Unmarshal(w.Body.Bytes(), &respBody)
	assert.NoError(t, err)
	assert.Equal(t, "Task not found", respBody.Message)
	assert.Nil(t, respBody.Data)

	mockRepo.AssertExpectations(t)
}

func TestDeleteTask(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router, mockRepo := setupTaskRouter()
	mockRepo.On("Delete", mock.Anything, "1").Return(nil)

	w := httptest.NewRecorder()

	req, err := http.NewRequest(http.MethodDelete, "/tasks/1", nil)
	assert.NoError(t, err)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	respBody := struct {
		Message string `json:"message"`
		Data    any    `json:"data"`
	}{}
	err = json.Unmarshal(w.Body.Bytes(), &respBody)
	assert.NoError(t, err)
	assert.Equal(t, "OK", respBody.Message)
	assert.Nil(t, respBody.Data)

	mockRepo.AssertExpectations(t)
}

func TestDeleteTaskNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router, mockRepo := setupTaskRouter()
	mockRepo.On("Delete", mock.Anything, "1").Return(sql.ErrNoRows)

	w := httptest.NewRecorder()

	req, err := http.NewRequest(http.MethodDelete, "/tasks/1", nil)
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)

	respBody := struct {
		Message string `json:"message"`
		Data    any    `json:"data"`
	}{}
	err = json.Unmarshal(w.Body.Bytes(), &respBody)
	assert.NoError(t, err)
	assert.Equal(t, "Task not found", respBody.Message)
	assert.Nil(t, respBody.Data)

	mockRepo.AssertExpectations(t)
}
