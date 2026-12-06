package domain

type ListRequest struct {
	CurrentPage *int64 `form:"current_page" binding:"omitempty,numeric,min=1"`
	PerPage     *int64 `form:"per_page" binding:"omitempty,numeric,min=1,max=50"`
}

type UpsertTaskRequest struct {
	Name   string `json:"name" binding:"required"`
	Status *uint8 `json:"status" binding:"required,oneof=0 1"`
}
