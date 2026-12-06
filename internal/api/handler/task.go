package handler

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/FallPrediction/task-crud/internal/domain"
	"github.com/gin-gonic/gin"
)

type TaskHandler struct {
	service domain.TaskServiceInterface
}

func (h *TaskHandler) List(c *gin.Context) {
	var request domain.ListRequest
	if err := c.ShouldBind(&request); err != nil {
		responseValidateError(c, err)
		return
	}
	if request.CurrentPage == nil {
		request.CurrentPage = new(int64(1))
	}
	if request.PerPage == nil {
		request.PerPage = new(int64(5))
	}
	tasks, err := h.service.List(c, request)
	if err != nil {
		responseInternalServerError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "OK",
		"data":    tasks,
	})
}

func (h *TaskHandler) Create(c *gin.Context) {
	var request domain.UpsertTaskRequest
	if err := c.ShouldBind(&request); err != nil {
		responseValidateError(c, err)
		return
	}
	task, err := h.service.Create(c, request)
	if err != nil {
		responseInternalServerError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"message": "OK",
		"data":    task,
	})
}

func (h *TaskHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var request domain.UpsertTaskRequest
	if err := c.ShouldBind(&request); err != nil {
		responseValidateError(c, err)
		return
	}
	err := h.service.Update(c, id, request)
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "Task not found",
			"data":    nil,
		})
		return
	} else if err != nil {
		responseInternalServerError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "OK",
		"data":    nil,
	})
}

func (h *TaskHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	err := h.service.Delete(c, id)
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "Task not found",
			"data":    nil,
		})
		return
	} else if err != nil {
		responseInternalServerError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "OK",
		"data":    nil,
	})
}

func NewTaskHandler(service domain.TaskServiceInterface) *TaskHandler {
	return &TaskHandler{service}
}
