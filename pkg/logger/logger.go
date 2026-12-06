package logger

import (
	"context"
	"io"
	"os"
	"time"

	"github.com/sirupsen/logrus"
)

const FieldComponent = "component"

type contextFieldsKey struct{}

// Logger supports structured fields and context-aware log calls.
type Logger interface {
	WithField(key string, value any) Logger
	WithFields(fields map[string]any) Logger
	Debug(ctx context.Context, format string, args ...any)
	Info(ctx context.Context, format string, args ...any)
	Warn(ctx context.Context, format string, args ...any)
	Error(ctx context.Context, format string, args ...any)
}

type appLogger struct {
	engine *logrus.Logger
	fields logrus.Fields
}

// NewLogger writes structured logs to stderr.
func NewLogger() Logger {
	return NewLoggerWithWriter(os.Stderr)
}

// NewLoggerWithWriter lets an application choose the log destination.
func NewLoggerWithWriter(output io.Writer) Logger {
	engine := logrus.New()
	engine.SetOutput(output)
	engine.SetFormatter(newFormatter())
	engine.SetLevel(newLevel())
	return &appLogger{engine: engine}
}

func newFormatter() logrus.Formatter {
	if os.Getenv("LOG_FORMAT") == "text" {
		return &logrus.TextFormatter{FullTimestamp: true}
	}
	return &logrus.JSONFormatter{
		FieldMap: logrus.FieldMap{
			logrus.FieldKeyTime:  "ts",
			logrus.FieldKeyLevel: "level",
			logrus.FieldKeyMsg:   "msg",
		},
	}
}

func newLevel() logrus.Level {
	level, err := logrus.ParseLevel(os.Getenv("LOG_LEVEL"))
	if err != nil {
		return logrus.InfoLevel
	}
	return level
}

// WithContextFields attaches fields to context-aware log calls downstream.
func WithContextFields(ctx context.Context, fields map[string]any) context.Context {
	merged := logrus.Fields{}
	if existing, ok := ctx.Value(contextFieldsKey{}).(logrus.Fields); ok {
		for key, value := range existing {
			merged[key] = value
		}
	}
	for key, value := range fields {
		merged[key] = value
	}
	return context.WithValue(ctx, contextFieldsKey{}, merged)
}

func (l *appLogger) WithField(key string, value any) Logger {
	return l.WithFields(map[string]any{key: value})
}

func (l *appLogger) WithFields(fields map[string]any) Logger {
	merged := logrus.Fields{}
	for key, value := range l.fields {
		merged[key] = value
	}
	for key, value := range fields {
		merged[key] = value
	}
	return &appLogger{engine: l.engine, fields: merged}
}

func (l *appLogger) entry(ctx context.Context) *logrus.Entry {
	fields := logrus.Fields{}
	for key, value := range l.fields {
		fields[key] = value
	}
	if ctx != nil {
		if attached, ok := ctx.Value(contextFieldsKey{}).(logrus.Fields); ok {
			for key, value := range attached {
				fields[key] = value
			}
		}
	}
	return l.engine.WithFields(fields).WithTime(time.Now().UTC())
}

func (l *appLogger) Debug(ctx context.Context, format string, args ...any) {
	l.entry(ctx).Debugf(format, args...)
}

func (l *appLogger) Info(ctx context.Context, format string, args ...any) {
	l.entry(ctx).Infof(format, args...)
}

func (l *appLogger) Warn(ctx context.Context, format string, args ...any) {
	l.entry(ctx).Warnf(format, args...)
}

func (l *appLogger) Error(ctx context.Context, format string, args ...any) {
	l.entry(ctx).Errorf(format, args...)
}
