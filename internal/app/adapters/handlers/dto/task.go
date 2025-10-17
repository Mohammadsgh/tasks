package dto

import (
	"time"
)

type CreateTaskReq struct {
	Assignee    string `binding:"required,min=3,max=200"`
	Title       string `binding:"required,min=3,max=200"`
	Description string `binding:"required,max=1000"`
	Status      string `gorm:"type:varchar(20);default:'pending'" binding:"eq=pending"`
}

type CreateTaskRes struct {
	ID          uint
	CreatedAt   time.Time `json:"created_at"`
	Assignee    string    `json:"assignee"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
}

type GetAllTasksResponse struct {
	ID          uint
	CreatedAt   time.Time `json:"created_at"`
	Assignee    string    `json:"assignee"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
}

type GetByIDTaskResponse struct {
	ID          uint
	CreatedAt   time.Time `json:"created_at"`
	Assignee    string    `json:"assignee"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
}

type UpdateTaskReq struct {
	Assignee    string `binding:"min=3,max=200"`
	Title       string `binding:"min=3,max=200"`
	Description string `binding:"max=1000"`
	Status      string `gorm:"type:varchar(20);default:'pending'" binding:"eq=pending"`
}

type UpdateTaskRes struct {
	ID          uint      `json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	Assignee    string    `json:"assignee"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
}
