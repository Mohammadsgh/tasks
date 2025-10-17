package http

import (
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	_ "tasks/docs" // Swagger docs
	docs "tasks/docs"
	"tasks/internal/intrastructure/metrics"
	"tasks/internal/intrastructure/middleware"
)

type TaskRouter struct {
	Handler *gin.Engine
}

func NewTaskRouter(taskHandler *TaskHandler) *TaskRouter {
	gin.SetMode(gin.ReleaseMode)
	docs.SwaggerInfo.BasePath = "/api/v1"
	r := gin.New()
	metrics.RegisterMetrics()
	r.Use(gin.Recovery())
	r.Use(middleware.PrometheusMiddleware())

	api := r.Group("/api/v1/")
	{
		api.POST("/tasks", taskHandler.CreateTask)
		api.GET("/tasks", taskHandler.GetAllTasks)
		api.GET("/tasks/:id", taskHandler.GetTaskByID)
		api.PUT("/tasks/:id", taskHandler.UpdateTask)
		api.DELETE("/tasks/:id", taskHandler.DeleteTask)
	}
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	return &TaskRouter{
		Handler: r,
	}
}
