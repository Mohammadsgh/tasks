package ports

import (
	"context"
	"tasks/internal/core/domain"
)

type Tasks interface {
	Create(ctx context.Context, task *domain.Task) error
	GetByID(ctx context.Context, id uint) (*domain.Task, error)
	GetAll(ctx context.Context, status, assignee string, page, limit int) ([]domain.Task, error)
	Update(ctx context.Context, task *domain.Task) error
	Delete(ctx context.Context, id uint) error
}
