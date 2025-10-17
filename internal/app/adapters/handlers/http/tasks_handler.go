package http

import (
	"errors"
	"net/http"
	"strconv"
	"tasks/internal/app/adapters/handlers/dto"
	"tasks/internal/core/domain"
	"tasks/internal/core/ports"
	"tasks/internal/intrastructure/metrics"
	"tasks/pkg/logging"
	"tasks/pkg/logging/keyval"

	"github.com/gin-gonic/gin"
)

type TaskHandler struct {
	taskService ports.Tasks
	logger      logging.Logger
}

func NewTaskHandler(taskService ports.Tasks, logger logging.Logger) *TaskHandler {
	return &TaskHandler{taskService: taskService, logger: logger}
}

// CreateTask godoc
// @Summary      Create a new task
// @Description  Create a new task with the provided JSON body
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Param        task  body      dto.CreateTaskReq  true  "Task to create"
// @Success      201   {object}  ResponseSuccess
// @Failure      400   {object}  ResponseFailure  "Invalid input"
// @Failure      500   {object}  ResponseFailure  "Failed to create task"
// @Router       /tasks [post]
func (h *TaskHandler) CreateTask(c *gin.Context) {
	var taskReq dto.CreateTaskReq
	if err := c.ShouldBindJSON(&taskReq); err != nil {
		h.logger.Error("invalid json body TaskHandler[CreateTask][ShouldBindJSON]", keyval.String("error", err.Error()))

		c.JSON(http.StatusBadRequest, MakeErrorResponseWithCode(http.StatusBadRequest, err))
		return
	}

	var task = domain.Task{
		Assignee:    taskReq.Assignee,
		Title:       taskReq.Title,
		Description: taskReq.Description,
		Status:      taskReq.Status,
	}
	if err := h.taskService.Create(c, &task); err != nil {
		h.logger.Error("error in TaskHandler[CreateTask][Create]", keyval.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError,
			MakeErrorResponseWithCode(http.StatusInternalServerError, errors.New("failed to create task")))
		return
	}

	metrics.TasksCount.Inc()

	var taskRes = dto.CreateTaskRes{
		ID:          task.ID,
		CreatedAt:   task.CreatedAt,
		Assignee:    task.Assignee,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
	}

	c.JSON(http.StatusCreated, MakeResponseSuccess(taskRes))
}

// GetAllTasks godoc
// @Summary      Get all tasks
// @Description  List all tasks in the system
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Success      201   {object}  ResponseSuccess
// @Failure      400   {object}  ResponseFailure  "failed to fetch tasks"
// @Failure      500   {object}  ResponseFailure  "failed to fetch tasks"
// @Router       /tasks [get]
func (h *TaskHandler) GetAllTasks(c *gin.Context) {
	status := c.Query("status")
	assignee := c.Query("assignee")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	tasks, err := h.taskService.GetAll(c, status, assignee, page, limit)
	if err != nil {
		h.logger.Error("error in TaskHandler[GetAllTasks][GetAll]", keyval.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError,
			MakeErrorResponseWithCode(http.StatusInternalServerError, errors.New("failed to fetch tasks")))
		return
	}
	tasksRes := make([]dto.GetAllTasksResponse, len(tasks))
	for i, task := range tasks {
		tasksRes[i] = dto.GetAllTasksResponse{
			ID:          task.ID,
			CreatedAt:   task.CreatedAt,
			Assignee:    task.Assignee,
			Title:       task.Title,
			Description: task.Description,
			Status:      task.Status,
		}
	}
	metrics.TasksCount.Set(float64(len(tasksRes)))
	c.JSON(http.StatusOK, MakeResponseSuccess(tasksRes))
}

// GetTaskByID godoc
// @Summary      Get a task by ID
// @Description  Retrieve a single task by its ID
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Task ID"
// @Success      200  {object}  ResponseSuccess
// @Failure      404  {object}  ResponseFailure  "Task not found"
// @Router       /tasks/{id} [get]
func (h *TaskHandler) GetTaskByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	task, err := h.taskService.GetByID(c, uint(id))
	if err != nil {
		h.logger.Error("error in TaskHandler[GetTaskByID][GetTaskByID]", keyval.String("error", err.Error()))
		c.JSON(http.StatusNotFound,
			MakeErrorResponseWithCode(http.StatusNotFound, errors.New("task not found")))
		return
	}

	var taskRes = dto.GetByIDTaskResponse{
		ID:          task.ID,
		CreatedAt:   task.CreatedAt,
		Description: task.Description,
		Assignee:    task.Assignee,
		Title:       task.Title,
		Status:      task.Status,
	}
	c.JSON(http.StatusOK, MakeResponseSuccess(taskRes))
}

// UpdateTask godoc
// @Summary      Update a task
// @Description  Update task details by ID
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Param        id    path      int          true  "Task ID"
// @Param        task  body      dto.UpdateTaskReq  true  "Updated task data"
// @Success      200   {object}  ResponseSuccess
// @Failure      400   {object}  ResponseFailure  "Invalid input"
// @Failure      404   {object}  ResponseFailure  "Task not found"
// @Failure      500   {object}  ResponseFailure  "Failed to update task"
// @Router       /tasks/{id} [put]
func (h *TaskHandler) UpdateTask(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	task, err := h.taskService.GetByID(c, uint(id))
	if err != nil {
		h.logger.Error("error in TaskHandler[UpdateTask][GetByID]", keyval.String("error", err.Error()))
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}

	var updated domain.Task
	if err := c.ShouldBindJSON(&updated); err != nil {
		h.logger.Error("error in TaskHandler[UpdateTask][ShouldBindJSON]", keyval.String("error", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task.Assignee = updated.Assignee
	task.Title = updated.Title
	task.Description = updated.Description
	task.Status = updated.Status

	if err := h.taskService.Update(c, task); err != nil {
		h.logger.Error("error in TaskHandler[UpdateTask][Update]", keyval.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update task"})
		return
	}
	var taskRes = dto.UpdateTaskRes{
		ID:          task.ID,
		CreatedAt:   task.CreatedAt,
		Assignee:    task.Assignee,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
	}

	c.JSON(http.StatusOK, MakeResponseSuccess(taskRes))
}

// DeleteTask godoc
// @Summary      Delete a task
// @Description  Delete a task by its ID
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Task ID"
// @Success      200  {object}  ResponseSuccess  "Task deleted"
// @Failure      500  {object}  ResponseFailure  "Failed to delete task"
// @Router       /tasks/{id} [delete]
func (h *TaskHandler) DeleteTask(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.taskService.Delete(c, uint(id)); err != nil {
		h.logger.Error("error in TaskHandler[UpdateTask][Update]", keyval.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete task"})
		return
	}
	metrics.TasksCount.Dec()
	c.JSON(http.StatusOK, MakeResponseSuccess("task deleted"))
}
