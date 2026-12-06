package domain

import (
	"github.com/gin-gonic/gin"
	"github.com/uptrace/bun"
)

type TaskRepositoryInterface interface {
	List(c *gin.Context, request ListRequest) ([]*Task, error)
	Create(c *gin.Context, request UpsertTaskRequest) (*Task, error)
	Update(c *gin.Context, id string, request UpsertTaskRequest) error
	Delete(c *gin.Context, id string) error
}

type TaskRepository struct {
	db *bun.DB
}

func (r *TaskRepository) List(c *gin.Context, request ListRequest) ([]*Task, error) {
	var tasks []*Task
	err := r.db.NewSelect().
		Model(&tasks).
		Limit(*request.PerPage).
		Offset((*request.CurrentPage - 1) * *request.PerPage).
		Order("id ASC").
		Scan(c)
	return tasks, err
}

func (r *TaskRepository) Create(c *gin.Context, request UpsertTaskRequest) (*Task, error) {
	task := &Task{Name: request.Name, Status: *request.Status}
	_, err := r.db.NewInsert().Model(task).Exec(c)
	return task, err
}

func (r *TaskRepository) Update(c *gin.Context, id string, request UpsertTaskRequest) error {
	task := new(Task)
	err := r.db.NewSelect().Model(task).Where("id = ?", id).Scan(c)
	if err != nil {
		return err
	}
	_, err = r.db.NewUpdate().
		Model(task).
		Set("name = ?", request.Name).
		Set("status = ?", request.Status).
		WherePK().
		Exec(c)
	return err
}

func (r *TaskRepository) Delete(c *gin.Context, id string) error {
	task := new(Task)
	err := r.db.NewSelect().Model(task).Where("id = ?", id).Scan(c)
	if err != nil {
		return err
	}
	_, err = r.db.NewDelete().
		Model(task).
		WherePK().
		Exec(c)
	return err
}

func NewTaskRepository(db *bun.DB) *TaskRepository {
	return &TaskRepository{db}
}
