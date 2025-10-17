package services

import (
	"context"
	"strconv"
	"tasks/config"
	"tasks/internal/app/adapters/providers/repository"
	"tasks/internal/core/domain"
	database "tasks/internal/intrastructure/db/postgres"
	"tasks/internal/intrastructure/redis"
	"tasks/pkg/logging"
	"testing"
)

func BenchmarkGetAllTasks(b *testing.B) {
	getConfig, _ := config.GetConfig()
	logger, _ := logging.NewLogger(getConfig)
	d := database.NewPostgresDB(nil, getConfig.Database)
	r := redis.NewRedisClient(getConfig.Redis)
	postgresRepo := repository.NewPostgresTaskRepo(d, logger)
	redisRepo := repository.NewRedisTaskRepo(r, logger)
	svc := NewTaskService(postgresRepo, redisRepo, logger)

	ctx := context.Background()

	for i := 0; i < 1000; i++ {
		_ = svc.Create(ctx, &domain.Task{
			Assignee:    "nima",
			Title:       "Task" + strconv.Itoa(i),
			Description: "Benchmark" + strconv.Itoa(i),
			Status:      "pending" + strconv.Itoa(i),
		})
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = svc.GetAll(ctx, "pending", "nima", 1, 10)
	}
}
