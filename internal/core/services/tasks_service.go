package services

import (
	"context"
	"errors"
	"fmt"
	"github.com/redis/go-redis/v9"
	"tasks/internal/app/adapters/providers/repository"
	"tasks/internal/core/domain"
	"tasks/internal/core/ports"
	"tasks/pkg/logging"
	"tasks/pkg/logging/keyval"
)

type taskService struct {
	postgresTaskRepo repository.PostgresTaskRepo
	redisTaskRepo    repository.RedisTaskRepo
	logger           logging.Logger
}

func NewTaskService(
	postgresTaskRepo repository.PostgresTaskRepo,
	redisTaskRepo repository.RedisTaskRepo,
	logger logging.Logger,
) ports.Tasks {
	return &taskService{
		postgresTaskRepo: postgresTaskRepo,
		redisTaskRepo:    redisTaskRepo,
		logger:           logger,
	}
}

func (l *taskService) Create(ctx context.Context, task *domain.Task) error {
	err := l.postgresTaskRepo.Create(ctx, task)
	if err != nil {
		l.logger.Error(
			"error in TaskService[Create][postgresCreate]",
			keyval.Any("error", err),
			keyval.Any("request", task),
		)
		return err
	}
	return nil
}

func (l *taskService) GetByID(ctx context.Context, id uint) (*domain.Task, error) {
	task, err := l.postgresTaskRepo.GetByID(ctx, id)
	if err != nil {
		l.logger.Error(
			"error in TaskService[GetByID][postgresGetByID]",
			keyval.Any("error", err),
			keyval.Any("request", task),
		)
		return nil, err
	}
	return task, nil
}

func (l *taskService) GetAll(ctx context.Context, status, assignee string, page, limit int) ([]domain.Task, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	cacheKey := fmt.Sprintf("tasks:status=%s:assignee=%s:page=%d:limit=%d", status, assignee, page, limit)

	cachedTasks, err := l.redisTaskRepo.Get(ctx, cacheKey)
	if err != nil {
		if !errors.Is(err, redis.Nil) {
			l.logger.Error(
				"error in TaskService[GetAll][RedisCache]",
				keyval.Any("error", err),
			)
			return nil, err
		}
	} else {
		return cachedTasks, nil
	}

	tasks, err := l.postgresTaskRepo.GetAll(ctx, status, assignee, page, limit)
	if err != nil {
		l.logger.Error(
			"error in TaskService[GetAll][postgresGetAll]",
			keyval.Any("error", err),
		)
		return nil, err
	}

	err = l.redisTaskRepo.Set(ctx, cacheKey, tasks)
	if err != nil {
		l.logger.Error(
			"error in TaskService[GetAll][redisSet]",
			keyval.Any("error", err),
			keyval.Any("tasks", tasks),
		)
		return nil, err
	}

	return tasks, nil
}

func (l *taskService) Update(ctx context.Context, task *domain.Task) error {
	task, err := l.postgresTaskRepo.GetByID(ctx, task.ID)
	if err != nil {
		l.logger.Error(
			"error in TaskService[Update][postgresGetByID]",
			keyval.Any("error", err),
		)
		return err
	}

	err = l.postgresTaskRepo.Update(ctx, task)
	if err != nil {
		l.logger.Error(
			"error in TaskService[Update][postgresUpdate]",
			keyval.Any("error", err),
		)
		return err
	}

	l.redisTaskRepo.InvalidateAllTaskCaches()
	return nil
}

func (l *taskService) Delete(ctx context.Context, id uint) error {
	err := l.postgresTaskRepo.Delete(ctx, id)
	if err != nil {
		l.logger.Error(
			"error in TaskService[Delete][postgresDelete]",
			keyval.Any("error", err),
		)
		return err
	}
	l.redisTaskRepo.InvalidateAllTaskCaches()
	return nil
}
