package repository

import (
	"context"
	"encoding/json"
	"github.com/redis/go-redis/v9"
	"tasks/internal/core/domain"
	"tasks/pkg/logging"
	"time"
)

type RedisTaskRepo interface {
	Set(ctx context.Context, key string, tasks []domain.Task) error
	Get(ctx context.Context, key string) ([]domain.Task, error)
	InvalidateAllTaskCaches()
}

type redisTaskRepo struct {
	redis  *redis.Client
	logger logging.Logger
}

func NewRedisTaskRepo(redis *redis.Client, l logging.Logger) RedisTaskRepo {
	return &redisTaskRepo{redis: redis, logger: l}
}

func (r *redisTaskRepo) Set(ctx context.Context, key string, tasks []domain.Task) error {
	bytes, _ := json.Marshal(tasks)
	err := r.redis.Set(ctx, key, bytes, 5*time.Minute).Err()
	if err != nil {
		return err
	}
	return nil
}

func (r *redisTaskRepo) Get(ctx context.Context, key string) ([]domain.Task, error) {
	cached, err := r.redis.Get(ctx, key).Result()
	if err != nil {
		return nil, err
	}
	var tasks []domain.Task
	if err := json.Unmarshal([]byte(cached), &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *redisTaskRepo) InvalidateAllTaskCaches() {
	iter := r.redis.Scan(context.Background(), 0, "tasks:*", 0).Iterator()
	for iter.Next(context.Background()) {
		r.redis.Del(context.Background(), iter.Val())
	}
}
