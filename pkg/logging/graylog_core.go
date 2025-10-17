package logging

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"tasks/config"
	"time"

	"go.uber.org/zap/zapcore"
)

type GraylogWriter struct {
	conn     net.Conn
	hostname string
	facility string
	service  string
	version  string
}

func NewGraylogCore(cfg *config.Graylog) (zapcore.Core, error) {
	writer, err := newGraylogWriter(cfg)
	if err != nil {
		return nil, err
	}
	encoderCfg := zapcore.EncoderConfig{
		TimeKey:      "time",
		LevelKey:     "level",
		MessageKey:   "message",
		CallerKey:    "caller",
		EncodeTime:   zapcore.ISO8601TimeEncoder,
		EncodeLevel:  zapcore.LowercaseLevelEncoder,
		EncodeCaller: zapcore.ShortCallerEncoder,
	}
	encoder := zapcore.NewJSONEncoder(encoderCfg)
	level := zapcore.DebugLevel
	core := zapcore.NewCore(encoder, zapcore.AddSync(writer), level)
	return core, nil
}

func newGraylogWriter(cfg *config.Graylog) (*GraylogWriter, error) {
	conn, err := net.Dial("udp", cfg.GraylogAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Graylog UDP: %w", err)
	}
	hostname, _ := os.Hostname()
	return &GraylogWriter{
		conn:     conn,
		hostname: hostname,
		facility: cfg.Facility,
		service:  cfg.ServiceName,
		version:  cfg.Version,
	}, nil
}

func (w *GraylogWriter) Write(p []byte) (n int, err error) {
	var logData map[string]interface{}
	if err := json.Unmarshal(p, &logData); err != nil {
		return 0, fmt.Errorf("failed to unmarshal zap log: %w", err)
	}
	gelf := map[string]interface{}{
		"version":       "1.1",
		"host":          w.hostname,
		"short_message": logData["message"],
		"timestamp":     float64(time.Now().UnixNano()) / 1e9,
		"level":         6,
		"_service":      w.service,
		"_version":      w.version,
		"_facility":     w.facility,
	}
	for k, v := range logData {
		if k != "message" {
			gelf["_"+k] = v
		}
	}
	msg, err := json.Marshal(gelf)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal GELF: %w", err)
	}
	return w.conn.Write(msg)
}

func (w *GraylogWriter) Sync() error {
	return nil
}
