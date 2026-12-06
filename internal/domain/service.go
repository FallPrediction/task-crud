package domain

import "github.com/gin-gonic/gin"

type TaskServiceInterface interface {
	List(c *gin.Context, request ListRequest) ([]*Task, error)
	Create(c *gin.Context, request UpsertTaskRequest) (*Task, error)
	Update(c *gin.Context, id string, request UpsertTaskRequest) error
	Delete(c *gin.Context, id string) error
}

type TaskService struct {
	repository TaskRepositoryInterface
}

func (s *TaskService) List(c *gin.Context, request ListRequest) ([]*Task, error) {
	return s.repository.List(c, request)
}

func (s *TaskService) Create(c *gin.Context, request UpsertTaskRequest) (*Task, error) {
	return s.repository.Create(c, request)
}

func (s *TaskService) Update(c *gin.Context, id string, request UpsertTaskRequest) error {
	return s.repository.Update(c, id, request)
}

func (s *TaskService) Delete(c *gin.Context, id string) error {
	return s.repository.Delete(c, id)
}

func NewTaskService(repository TaskRepositoryInterface) *TaskService {
	return &TaskService{repository: repository}
}
