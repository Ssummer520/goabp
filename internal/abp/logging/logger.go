package logging

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Logger interface {
	Debug(msg string, fields ...zap.Field)
	Info(msg string, fields ...zap.Field)
	Warn(msg string, fields ...zap.Field)
	Error(msg string, fields ...zap.Field)
	Fatal(msg string, fields ...zap.Field)
	With(fields ...zap.Field) Logger
}

type zapLogger struct {
	*zap.Logger
}

func NewZapLogger(logger *zap.Logger) Logger {
	return &zapLogger{Logger: logger}
}

func (l *zapLogger) With(fields ...zap.Field) Logger {
	return &zapLogger{Logger: l.Logger.With(fields...)}
}

type Fields map[string]any

func F(key string, val any) zap.Field {
	return zap.Any(key, val)
}

func String(key, val string) zap.Field       { return zap.String(key, val) }
func Int(key string, val int) zap.Field      { return zap.Int(key, val) }
func Int64(key string, val int64) zap.Field  { return zap.Int64(key, val) }
func Bool(key string, val bool) zap.Field    { return zap.Bool(key, val) }
func Duration(key string, val any) zap.Field { return zap.Duration(key, val.(zapcore.Duration)) }
func Error(key string, err error) zap.Field  { return zap.Error(err) }
func Any(key string, val any) zap.Field      { return zap.Any(key, val) }

func Sprintf(format string, args ...any) string {
	return zap.Sprintf(format, args...)
}
