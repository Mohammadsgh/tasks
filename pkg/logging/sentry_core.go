package logging

import (
	"tasks/config"
	"time"

	"github.com/getsentry/sentry-go"
	"go.uber.org/zap/zapcore"
)

type sentryCore struct {
	Level   zapcore.Level
	Service string
	Version string
}

func NewSentryCore(cfg *config.Sentry) (zapcore.Core, error) {
	err := sentry.Init(sentry.ClientOptions{
		Dsn:         cfg.DSN,
		Environment: cfg.ServiceName,
		Release:     cfg.Version,
	})
	if err != nil {
		return nil, err
	}
	return &sentryCore{
		Level:   zapcore.ErrorLevel,
		Service: cfg.ServiceName,
		Version: cfg.Version,
	}, nil
}

func (c *sentryCore) Enabled(lvl zapcore.Level) bool {
	return lvl >= c.Level
}

func (c *sentryCore) With(fields []zapcore.Field) zapcore.Core {
	return c
}

func (c *sentryCore) Check(ent zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if c.Enabled(ent.Level) {
		return ce.AddCore(ent, c)
	}
	return ce
}

func (c *sentryCore) Write(ent zapcore.Entry, fields []zapcore.Field) error {
	data := make(map[string]any)
	for _, f := range fields {
		data[f.Key] = f.Interface
	}
	event := sentry.NewEvent()
	event.Message = ent.Message
	event.Timestamp = ent.Time
	event.Level = convertSentryLevel(ent.Level)
	event.Platform = "go"
	event.Environment = c.Service
	event.Release = c.Version
	event.Extra = data
	if ent.Stack != "" {
		event.Exception = []sentry.Exception{
			{
				Type:       ent.LoggerName,
				Value:      ent.Message,
				Stacktrace: &sentry.Stacktrace{Frames: []sentry.Frame{{Function: ent.Caller.Function}}},
			},
		}
	}
	sentry.CaptureEvent(event)
	return nil
}

func (c *sentryCore) Sync() error {
	sentry.Flush(2 * time.Second)
	return nil
}

func convertSentryLevel(level zapcore.Level) sentry.Level {
	switch level {
	case zapcore.DebugLevel:
		return sentry.LevelDebug
	case zapcore.InfoLevel:
		return sentry.LevelInfo
	case zapcore.WarnLevel:
		return sentry.LevelWarning
	case zapcore.ErrorLevel:
		return sentry.LevelError
	case zapcore.DPanicLevel, zapcore.PanicLevel, zapcore.FatalLevel:
		return sentry.LevelFatal
	default:
		return sentry.LevelError
	}
}
