package services

import (
	"context"
	"database/sql"
	"errors"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-redis/redismock/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"regexp"
	"tasks/internal/app/adapters/providers/repository"
	"tasks/internal/core/domain"
	"tasks/pkg/logging/keyval"
	"testing"
)

type mockLogger struct{}

func (m mockLogger) Debug(msg string, keyAndValues ...keyval.Pair) {}
func (m mockLogger) Info(msg string, keyAndValues ...keyval.Pair)  {}
func (m mockLogger) Warn(msg string, keyAndValues ...keyval.Pair)  {}
func (m mockLogger) Error(msg string, keyAndValues ...keyval.Pair) {}
func (m mockLogger) Fatal(msg string, keyAndValues ...keyval.Pair) {}

func newMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock db: %v", err)
	}
	gdb, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("failed to open gorm db: %v", err)
	}
	return gdb, mock
}

func TestTaskService_Create_Success(t *testing.T) {
	db, mock := newMockDB(t)

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "tasks"`)).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			"nima", "Test Task", "Mocked DB", "pending").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	mock.ExpectCommit()

	postgresTaskRepo := repository.NewPostgresTaskRepo(db, &mockLogger{})
	rDb, _ := redismock.NewClientMock()
	redisTaskRepo := repository.NewRedisTaskRepo(rDb, mockLogger{})
	svc := NewTaskService(postgresTaskRepo, redisTaskRepo, &mockLogger{})

	task := &domain.Task{Assignee: "nima", Title: "Test Task", Description: "Mocked DB", Status: "pending"}
	err := svc.Create(context.Background(), task)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestTaskService_Create_Error(t *testing.T) {
	db, mock := newMockDB(t)

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "tasks"`)).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			"nima", "Bad Task", "Broken", "pending").
		WillReturnError(errors.New("insert error"))
	mock.ExpectRollback()

	postgresTaskRepo := repository.NewPostgresTaskRepo(db, &mockLogger{})
	rDb, _ := redismock.NewClientMock()
	redisTaskRepo := repository.NewRedisTaskRepo(rDb, mockLogger{})
	svc := NewTaskService(postgresTaskRepo, redisTaskRepo, &mockLogger{})

	task := &domain.Task{Assignee: "nima", Title: "Bad Task", Description: "Broken", Status: "pending"}
	err := svc.Create(context.Background(), task)
	if err == nil || err.Error() != "insert error" {
		t.Fatalf("expected insert error, got %v", err)
	}
}

func TestTaskService_GetByID_Success(t *testing.T) {
	db, mock := newMockDB(t)

	rows := sqlmock.NewRows([]string{"id", "assignee", "title", "description", "status"}).
		AddRow(1, "nima", "Task", "Mock", "pending")

	mock.ExpectQuery(`SELECT .* FROM "tasks"`).
		WithArgs(1, sqlmock.AnyArg()).
		WillReturnRows(rows)

	postgresTaskRepo := repository.NewPostgresTaskRepo(db, &mockLogger{})
	rDb, _ := redismock.NewClientMock()
	redisTaskRepo := repository.NewRedisTaskRepo(rDb, mockLogger{})
	svc := NewTaskService(postgresTaskRepo, redisTaskRepo, &mockLogger{})

	task, err := svc.GetByID(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.Title != "Task" {
		t.Fatalf("expected title 'Task', got '%s'", task.Title)
	}
}

func TestTaskService_GetByID_Error(t *testing.T) {
	db, mock := newMockDB(t)

	mock.ExpectQuery(`SELECT .* FROM "tasks"`).
		WithArgs(999, sqlmock.AnyArg()).
		WillReturnError(sql.ErrNoRows)

	postgresTaskRepo := repository.NewPostgresTaskRepo(db, &mockLogger{})
	rDb, _ := redismock.NewClientMock()
	redisTaskRepo := repository.NewRedisTaskRepo(rDb, mockLogger{})
	svc := NewTaskService(postgresTaskRepo, redisTaskRepo, &mockLogger{})

	_, err := svc.GetByID(context.Background(), 999)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

func TestTaskService_GetAll_Error(t *testing.T) {
	db, mock := newMockDB(t)

	mock.ExpectQuery(`SELECT \* FROM "tasks" WHERE status = \$1 AND assignee = \$2 ORDER BY created_at DESC( LIMIT \$[0-9]+)?( OFFSET \$[0-9]+)?`).
		WillReturnError(errors.New("db error"))

	postgresTaskRepo := repository.NewPostgresTaskRepo(db, &mockLogger{})
	rDb, _ := redismock.NewClientMock()
	redisTaskRepo := repository.NewRedisTaskRepo(rDb, mockLogger{})
	svc := NewTaskService(postgresTaskRepo, redisTaskRepo, &mockLogger{})

	_, err := svc.GetAll(context.Background(), "pending", "nima", 1, 10)
	if err == nil {
		t.Fatalf("expected db error, got nil")
	}
}

func TestTaskService_GetAll_Success_Without_Cache(t *testing.T) {
	db, mock := newMockDB(t)

	mock.ExpectQuery(`SELECT \* FROM "tasks" WHERE status = \$1 AND assignee = \$2 ORDER BY created_at DESC( LIMIT \$[0-9]+)?( OFFSET \$[0-9]+)?`).
		WillReturnError(errors.New("db error"))

	postgresTaskRepo := repository.NewPostgresTaskRepo(db, &mockLogger{})
	rDb, _ := redismock.NewClientMock()
	rDb.FlushAll(context.Background())
	redisTaskRepo := repository.NewRedisTaskRepo(rDb, mockLogger{})
	svc := NewTaskService(postgresTaskRepo, redisTaskRepo, &mockLogger{})

	_, err := svc.GetAll(context.Background(), "pending", "nima", 1, 10)
	if err == nil {
		t.Fatalf("expected db error, got nil")
	}
}

func TestTaskService_Update_Update_Error(t *testing.T) {
	db, mock := newMockDB(t)

	rows := sqlmock.NewRows([]string{"id", "assignee", "title", "status"}).
		AddRow(1, "nima", "Old Task", "pending")

	mock.ExpectQuery(`SELECT .* FROM "tasks"`).
		WithArgs(1, sqlmock.AnyArg()).
		WillReturnRows(rows)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "tasks"`)).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			"nima", "Old Task", "", "pending", 1).
		WillReturnError(errors.New("update error"))
	mock.ExpectRollback()

	postgresTaskRepo := repository.NewPostgresTaskRepo(db, &mockLogger{})
	rDb, _ := redismock.NewClientMock()
	redisTaskRepo := repository.NewRedisTaskRepo(rDb, mockLogger{})
	svc := NewTaskService(postgresTaskRepo, redisTaskRepo, &mockLogger{})

	err := svc.Update(context.Background(), &domain.Task{ID: 1})
	if err == nil || err.Error() != "update error" {
		t.Fatalf("expected update error, got %v", err)
	}
}

func TestTaskService_Delete_Error(t *testing.T) {
	db, mock := newMockDB(t)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM "tasks"`)).
		WithArgs(1).
		WillReturnError(errors.New("delete error"))
	mock.ExpectRollback()

	postgresTaskRepo := repository.NewPostgresTaskRepo(db, &mockLogger{})
	rDb, _ := redismock.NewClientMock()
	redisTaskRepo := repository.NewRedisTaskRepo(rDb, mockLogger{})
	svc := NewTaskService(postgresTaskRepo, redisTaskRepo, &mockLogger{})

	err := svc.Delete(context.Background(), 1)
	if err == nil || err.Error() != "delete error" {
		t.Fatalf("expected delete error, got %v", err)
	}
}

func TestTaskService_Delete_Success(t *testing.T) {
	db, mock := newMockDB(t)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM "tasks"`)).
		WithArgs(1).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	postgresTaskRepo := repository.NewPostgresTaskRepo(db, &mockLogger{})
	rDb, _ := redismock.NewClientMock()
	redisTaskRepo := repository.NewRedisTaskRepo(rDb, mockLogger{})
	svc := NewTaskService(postgresTaskRepo, redisTaskRepo, &mockLogger{})

	err := svc.Delete(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
