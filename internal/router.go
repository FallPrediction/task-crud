package internal

import (
	"github.com/FallPrediction/task-crud/internal/api/handler"
	"github.com/FallPrediction/task-crud/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/uptrace/bun"
)

func NewRouter(db *bun.DB) *gin.Engine {
	router := gin.Default()
	{
		task := router.Group("tasks")
		h := handler.NewTaskHandler(domain.NewTaskService(domain.NewTaskRepository(db)))
		task.GET("", h.List)
		task.POST("", h.Create)
		task.PUT("/:id", h.Update)
		task.DELETE("/:id", h.Delete)
	}
	return router
}
