package redis

import (
	"context"
	"github.com/redis/go-redis/v9"
	"log"
	"tasks/config"
)

func NewRedisClient(cfg config.Redis) *redis.Client {
	var rdb = redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       0,
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("failed to connect to redis: %v", err)
	}
	return rdb
}
