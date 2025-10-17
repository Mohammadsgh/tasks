package repository

import (
	"context"
	"gorm.io/gorm"
	"tasks/internal/core/domain"
	"tasks/pkg/logging"
	"tasks/pkg/logging/keyval"
)

type PostgresTaskRepo interface {
	Create(ctx context.Context, task *domain.Task) error
	GetByID(ctx context.Context, id uint) (*domain.Task, error)
	GetAll(ctx context.Context, status, assignee string, page, limit int) ([]domain.Task, error)
	Update(ctx context.Context, task *domain.Task) error
	Delete(ctx context.Context, id uint) error
}

type postgresTaskRepo struct {
	db     *gorm.DB
	logger logging.Logger
}

func NewPostgresTaskRepo(db *gorm.DB, l logging.Logger) PostgresTaskRepo {
	return &postgresTaskRepo{db: db, logger: l}
}

func (r *postgresTaskRepo) Create(ctx context.Context, task *domain.Task) error {
	if err := r.db.WithContext(ctx).Create(task).Error; err != nil {
		r.logger.Error("error creating task in postgres task repo",
			keyval.String("error", err.Error()),
			keyval.Any("request", task),
		)
		return err
	}
	return nil
}

func (r *postgresTaskRepo) GetByID(ctx context.Context, id uint) (*domain.Task, error) {
	var task domain.Task
	if err := r.db.WithContext(ctx).First(&task, id).Error; err != nil {
		r.logger.Error("error getting task by id in postgres task repo",
			keyval.String("error", err.Error()),
			keyval.Any("id", id),
		)
		return nil, err
	}
	return &task, nil
}

func (r *postgresTaskRepo) GetAll(ctx context.Context, status, assignee string, page, limit int) ([]domain.Task, error) {
	var tasks []domain.Task
	query := r.db.WithContext(ctx).Model(&domain.Task{})

	if status != "" {
		query = query.Where("status = ?", status)
	}
	if assignee != "" {
		query = query.Where("assignee = ?", assignee)
	}

	offset := (page - 1) * limit

	err := query.
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&tasks).Error
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *postgresTaskRepo) Update(ctx context.Context, task *domain.Task) error {
	if err := r.db.WithContext(ctx).Save(task).Error; err != nil {
		r.logger.Error("error updating task in postgres task repo",
			keyval.String("error", err.Error()),
			keyval.Any("request", task),
		)
		return err
	}
	return nil
}

func (r *postgresTaskRepo) Delete(ctx context.Context, id uint) error {
	if err := r.db.WithContext(ctx).Delete(&domain.Task{}, id).Error; err != nil {
		r.logger.Error("error deleting task in postgres task repo",
			keyval.String("error", err.Error()),
			keyval.Any("id", id),
		)
		return err
	}
	return nil
}
