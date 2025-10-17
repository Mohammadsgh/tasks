package repository

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/go-redis/redismock/v9"
	"github.com/stretchr/testify/assert"
	"tasks/internal/core/domain"
)

func TestRedisTaskRepo_Set_Success(t *testing.T) {
	db, mock := redismock.NewClientMock()
	repo := NewRedisTaskRepo(db, mockLogger{})

	ctx := context.Background()
	key := "tasks:user1"
	tasks := []domain.Task{{ID: 1, Title: "Test"}}

	data, _ := json.Marshal(tasks)

	mock.ExpectSet(key, data, 5*time.Minute).SetVal("OK")

	err := repo.Set(ctx, key, tasks)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestRedisTaskRepo_Set_Error(t *testing.T) {
	db, mock := redismock.NewClientMock()
	repo := NewRedisTaskRepo(db, mockLogger{})

	ctx := context.Background()
	key := "tasks:user1"
	tasks := []domain.Task{{ID: 1, Title: "Test"}}

	data, _ := json.Marshal(tasks)

	mock.ExpectSet(key, data, 5*time.Minute).SetErr(errors.New("redis down"))

	err := repo.Set(ctx, key, tasks)
	assert.Error(t, err)
	assert.EqualError(t, err, "redis down")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestRedisTaskRepo_Get_Success(t *testing.T) {
	db, mock := redismock.NewClientMock()
	repo := NewRedisTaskRepo(db, mockLogger{})

	ctx := context.Background()
	key := "tasks:user1"
	tasks := []domain.Task{{ID: 2, Title: "Mocked"}}

	data, _ := json.Marshal(tasks)
	mock.ExpectGet(key).SetVal(string(data))

	got, err := repo.Get(ctx, key)
	assert.NoError(t, err)
	assert.Equal(t, tasks, got)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestRedisTaskRepo_Get_Error(t *testing.T) {
	db, mock := redismock.NewClientMock()
	repo := NewRedisTaskRepo(db, mockLogger{})

	ctx := context.Background()
	key := "tasks:user1"

	mock.ExpectGet(key).SetErr(errors.New("missing key"))

	tasks, err := repo.Get(ctx, key)
	assert.Nil(t, tasks)
	assert.Error(t, err)
	assert.EqualError(t, err, "missing key")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestRedisTaskRepo_Get_UnmarshalError(t *testing.T) {
	db, mock := redismock.NewClientMock()
	repo := NewRedisTaskRepo(db, mockLogger{})

	ctx := context.Background()
	key := "tasks:user1"

	mock.ExpectGet(key).SetVal("{invalid json}")

	tasks, err := repo.Get(ctx, key)
	assert.Nil(t, tasks)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid character")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestRedisTaskRepo_InvalidateAllTaskCaches(t *testing.T) {
	db, mock := redismock.NewClientMock()
	repo := NewRedisTaskRepo(db, mockLogger{})

	iter := mock.ExpectScan(0, "tasks:*", 0)
	iter.SetVal([]string{"tasks:1", "tasks:2"}, 0)

	mock.ExpectDel("tasks:1").SetVal(1)
	mock.ExpectDel("tasks:2").SetVal(1)

	repo.InvalidateAllTaskCaches()
	assert.NoError(t, mock.ExpectationsWereMet())
}
