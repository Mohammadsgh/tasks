package repository

import (
	"context"
	"errors"
	"regexp"
	"tasks/pkg/logging/keyval"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"tasks/internal/core/domain"
)

type mockLogger struct{}

func (m mockLogger) Debug(msg string, keyAndValues ...keyval.Pair) {}
func (m mockLogger) Info(msg string, keyAndValues ...keyval.Pair)  {}
func (m mockLogger) Warn(msg string, keyAndValues ...keyval.Pair)  {}
func (m mockLogger) Error(msg string, keyAndValues ...keyval.Pair) {}
func (m mockLogger) Fatal(msg string, keyAndValues ...keyval.Pair) {}

func setupMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock, func()) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)

	dialector := postgres.New(postgres.Config{
		Conn: db,
	})

	gormDB, err := gorm.Open(dialector, &gorm.Config{})
	assert.NoError(t, err)

	cleanup := func() { db.Close() }
	return gormDB, mock, cleanup
}

func TestCreate_Success(t *testing.T) {
	db, mock, cleanup := setupMockDB(t)
	defer cleanup()

	repo := NewPostgresTaskRepo(db, mockLogger{})
	ctx := context.Background()
	task := &domain.Task{ID: 1, Title: "Test Task"}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "tasks"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	mock.ExpectCommit()

	err := repo.Create(ctx, task)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestCreate_Error(t *testing.T) {
	db, mock, cleanup := setupMockDB(t)
	defer cleanup()

	repo := NewPostgresTaskRepo(db, mockLogger{})
	ctx := context.Background()
	task := &domain.Task{Title: "Fail"}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "tasks"`)).
		WillReturnError(errors.New("insert error"))
	mock.ExpectRollback()

	err := repo.Create(ctx, task)
	assert.Error(t, err)
}

func TestGetByID_Success(t *testing.T) {
	db, mock, cleanup := setupMockDB(t)
	defer cleanup()

	repo := NewPostgresTaskRepo(db, mockLogger{})
	ctx := context.Background()

	rows := sqlmock.NewRows([]string{"id", "title"}).AddRow(1, "Test Task")

	mock.ExpectQuery(`SELECT \* FROM "tasks" WHERE "tasks"\."id" = \$1 ORDER BY "tasks"\."id" LIMIT \$[0-9]+`).
		WithArgs(uint(1), sqlmock.AnyArg()).
		WillReturnRows(rows)

	task, err := repo.GetByID(ctx, 1)
	assert.NoError(t, err)
	assert.NotNil(t, task)
	assert.Equal(t, "Test Task", task.Title)
}

func TestGetByID_Error(t *testing.T) {
	db, mock, cleanup := setupMockDB(t)
	defer cleanup()

	repo := NewPostgresTaskRepo(db, mockLogger{})
	ctx := context.Background()

	mock.ExpectQuery(`SELECT \* FROM "tasks" WHERE "tasks"\."id" = \$1 ORDER BY "tasks"\."id" LIMIT \$[0-9]+`).
		WithArgs(uint(1), sqlmock.AnyArg()).
		WillReturnError(errors.New("not found"))

	task, err := repo.GetByID(ctx, 1)
	assert.Error(t, err)
	assert.Nil(t, task)
}

func TestGetAll_Success(t *testing.T) {
	db, mock, cleanup := setupMockDB(t)
	defer cleanup()

	repo := NewPostgresTaskRepo(db, mockLogger{})
	ctx := context.Background()

	rows := sqlmock.NewRows([]string{"id", "assignee", "title", "status"}).
		AddRow(1, "nima", "Task1", "pending").
		AddRow(2, "nima", "Task2", "pending")

	mock.ExpectQuery(`SELECT \* FROM "tasks" WHERE status = \$1 AND assignee = \$2 ORDER BY created_at DESC( LIMIT \$[0-9]+)?( OFFSET \$[0-9]+)?`).
		WithArgs("pending", "nima", 10).
		WillReturnRows(rows)

	tasks, err := repo.GetAll(ctx, "pending", "nima", 1, 10)
	assert.NoError(t, err)
	assert.Len(t, tasks, 2)
}

func TestGetAll_Error(t *testing.T) {
	db, mock, cleanup := setupMockDB(t)
	defer cleanup()

	repo := NewPostgresTaskRepo(db, mockLogger{})
	ctx := context.Background()

	mock.ExpectQuery(`SELECT \* FROM "tasks" WHERE status = \$1 AND assignee = \$2 ORDER BY created_at DESC( LIMIT \$[0-9]+)?( OFFSET \$[0-9]+)?`).
		WillReturnError(errors.New("db error"))

	tasks, err := repo.GetAll(ctx, "pending", "nima", 1, 10)
	assert.Error(t, err)
	assert.Nil(t, tasks)
}

func TestUpdate_Success(t *testing.T) {
	db, mock, cleanup := setupMockDB(t)
	defer cleanup()

	repo := NewPostgresTaskRepo(db, mockLogger{})
	ctx := context.Background()

	task := &domain.Task{ID: 1, Title: "Updated"}

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "tasks"`)).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err := repo.Update(ctx, task)
	assert.NoError(t, err)
}

func TestUpdate_Error(t *testing.T) {
	db, mock, cleanup := setupMockDB(t)
	defer cleanup()

	repo := NewPostgresTaskRepo(db, mockLogger{})
	ctx := context.Background()

	task := &domain.Task{ID: 1, Title: "Fail"}

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "tasks"`)).
		WillReturnError(errors.New("update error"))
	mock.ExpectRollback()

	err := repo.Update(ctx, task)
	assert.Error(t, err)
}

func TestDelete_Success(t *testing.T) {
	db, mock, cleanup := setupMockDB(t)
	defer cleanup()

	repo := NewPostgresTaskRepo(db, mockLogger{})
	ctx := context.Background()

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM "tasks" WHERE "tasks"."id" = $1`)).
		WithArgs(uint(1)).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err := repo.Delete(ctx, 1)
	assert.NoError(t, err)
}

func TestDelete_Error(t *testing.T) {
	db, mock, cleanup := setupMockDB(t)
	defer cleanup()

	repo := NewPostgresTaskRepo(db, mockLogger{})
	ctx := context.Background()

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM "tasks" WHERE "tasks"."id" = $1`)).
		WithArgs(uint(1)).
		WillReturnError(errors.New("delete error"))
	mock.ExpectRollback()

	err := repo.Delete(ctx, 1)
	assert.Error(t, err)
}
