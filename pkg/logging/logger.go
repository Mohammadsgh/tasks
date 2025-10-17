package logging

import (
	"os"
	"strings"
	"tasks/config"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func NewLogger(cfg config.Config) (Logger, error) {
	var cores []zapcore.Core
	consoleEncoderCfg := zap.NewProductionEncoderConfig()
	consoleEncoderCfg.TimeKey = "timestamp"
	consoleEncoderCfg.EncodeTime = zapcore.ISO8601TimeEncoder
	consoleEncoderCfg.EncodeLevel = zapcore.CapitalColorLevelEncoder

	consoleCore := zapcore.NewCore(
		zapcore.NewConsoleEncoder(consoleEncoderCfg),
		zapcore.Lock(os.Stdout),
		zap.DebugLevel,
	)
	cores = append(cores, consoleCore)
	if !strings.EqualFold(cfg.Graylog.GraylogAddress, "") {
		graylogCore, err := NewGraylogCore(&cfg.Graylog)
		if err != nil {
			return nil, err
		}
		cores = append(cores, graylogCore)
	}

	if !strings.EqualFold(cfg.Sentry.DSN, "") {
		sentryCore, err := NewSentryCore(&cfg.Sentry)
		if err != nil {
			return nil, err
		}
		cores = append(cores, sentryCore)
	}
	core := zapcore.NewTee(cores...)
	z := zap.New(core)
	return &zapLogger{zap: z}, nil
}
