package main

import (
	"context"
	"errors"
	"fmt"
	"go.uber.org/fx"
	nethttp "net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"syscall"
	"tasks/config"
	"tasks/internal/app/adapters/handlers/http"
	"tasks/internal/app/adapters/providers/repository"
	"tasks/internal/core/services"
	"tasks/internal/intrastructure/db/postgres"
	"tasks/internal/intrastructure/redis"
	"tasks/pkg/logging"
	"tasks/pkg/logging/keyval"
)

// @title           Tasks API
// @version         1.0
// @description     This is a simple task management API.
// @host            localhost:8080
// @BasePath        /api/v1

func main() {
	fx.New(
		fx.Provide(
			config.GetConfig,
			func(cfg config.Config) config.Database {
				return cfg.Database
			},
			func(cfg config.Config) config.Redis {
				return cfg.Redis
			},
			logging.NewLogger,
			database.NewPostgresDB,
			redis.NewRedisClient,
		),
		fx.Provide(
			repository.NewPostgresTaskRepo,
			repository.NewRedisTaskRepo,
		),
		fx.Provide(
			services.NewTaskService,
		),
		fx.Provide(
			http.NewTaskHandler,
		),

		fx.Provide(
			http.NewTaskRouter,
		),
		fx.Invoke(
			newMetrics,
			startHTTPServers,
			handleShutdown,
		),
	).Run()
}

func startHTTPServers(lc fx.Lifecycle, cfg config.Config, logger logging.Logger, taskRouter *http.TaskRouter) {
	go func() {
		fmt.Println("LOGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGG")
		err := nethttp.ListenAndServe(":6060", nil)
		if err != nil {
			panic(err)
		} // pprof server
	}()

	httpServer := &nethttp.Server{
		Addr:    cfg.Server.HttpAddress,
		Handler: taskRouter.Handler,
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				logger.Info("starting http server on: " + cfg.Server.HttpAddress)
				if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, nethttp.ErrServerClosed) {
					logger.Error("http check server stopped unexpectedly", keyval.Error(err))
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			logger.Info("Shutting down http server")
			err := httpServer.Shutdown(ctx)
			if err != nil {
				panic(err)
			}
			return nil
		},
	})
}

func handleShutdown(lc fx.Lifecycle, logger logging.Logger) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				sig := make(chan os.Signal, 1)
				signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
				<-sig
				logger.Info("Shutdown signal received")
				os.Exit(0)
			}()
			return nil
		},
	})
}

func newMetrics() {
	//metrics.New(AppName)
}
