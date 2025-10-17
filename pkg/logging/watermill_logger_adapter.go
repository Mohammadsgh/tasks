package logging

import (
	"github.com/ThreeDotsLabs/watermill"
	"tasks/pkg/logging/keyval"

	"go.uber.org/zap"
)

type WatermillZapLogger struct {
	l      Logger
	fields watermill.LogFields
}

func NewWatermillZapLogger(z Logger) watermill.LoggerAdapter {
	return &WatermillZapLogger{l: z}
}

func convertZapFieldsToKeypair(fs []zap.Field) []keyval.Pair {
	result := make([]keyval.Pair, 0, len(fs))
	for _, f := range fs {
		result = append(result, keyval.Pair{
			Key:       f.Key,
			Type:      f.Type,
			Integer:   f.Integer,
			String:    f.String,
			Interface: f.Interface,
		})
	}
	return result
}

func (l *WatermillZapLogger) Error(msg string, err error, fields watermill.LogFields) {
	fields = l.fields.Add(fields)
	fs := make([]zap.Field, 0, len(fields)+1)
	fs = append(fs, zap.Error(err))
	for k, v := range fields {
		fs = append(fs, zap.Any(k, v))
	}

	l.l.Error(msg, convertZapFieldsToKeypair(fs)...)
}

func (l *WatermillZapLogger) Info(msg string, fields watermill.LogFields) {
	fields = l.fields.Add(fields)
	fs := make([]zap.Field, 0, len(fields)+1)
	for k, v := range fields {
		fs = append(fs, zap.Any(k, v))
	}
	l.l.Info(msg, convertZapFieldsToKeypair(fs)...)
}

func (l *WatermillZapLogger) Debug(msg string, fields watermill.LogFields) {
	fields = l.fields.Add(fields)
	fs := make([]zap.Field, 0, len(fields)+1)
	for k, v := range fields {
		fs = append(fs, zap.Any(k, v))
	}
	l.l.Debug(msg, convertZapFieldsToKeypair(fs)...)
}

func (l *WatermillZapLogger) Trace(msg string, fields watermill.LogFields) {
	fields = l.fields.Add(fields)
	fs := make([]zap.Field, 0, len(fields)+1)
	for k, v := range fields {
		fs = append(fs, zap.Any(k, v))
	}
	l.l.Debug(msg, convertZapFieldsToKeypair(fs)...)
}

func (l *WatermillZapLogger) With(fields watermill.LogFields) watermill.LoggerAdapter {
	return &WatermillZapLogger{
		l:      l.l,
		fields: l.fields.Add(fields),
	}
}
