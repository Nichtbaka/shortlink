package logger

import (
	"context"
	"log/slog"
	"os"
)

// Logger — обертка над slog
type Logger struct {
	*slog.Logger
}

// NewLogger создает новый логгер (Factory Pattern)
func NewLogger(level string, jsonFormat bool) *Logger {
	var logLevel slog.Level
	switch level {
	case "debug":
		logLevel = slog.LevelDebug
	case "info":
		logLevel = slog.LevelInfo
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}

	var handler slog.Handler
	if jsonFormat {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: logLevel,
		})
	} else {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: logLevel,
		})
	}

	return &Logger{
		Logger: slog.New(handler),
	}
}

// GlobalLogger — глобальный экземпляр логгера (Singleton)
var GlobalLogger *Logger

// InitGlobalLogger инициализирует глобальный логгер
func InitGlobalLogger(level string, jsonFormat bool) {
	GlobalLogger = NewLogger(level, jsonFormat)
}

// InfoContext — удобный метод с контекстом
func (l *Logger) InfoContext(ctx context.Context, msg string, args ...any) {
	l.Logger.InfoContext(ctx, msg, args...)
}

// DebugContext — удобный метод с контекстом
func (l *Logger) DebugContext(ctx context.Context, msg string, args ...any) {
	l.Logger.DebugContext(ctx, msg, args...)
}

// ErrorContext — удобный метод с контекстом
func (l *Logger) ErrorContext(ctx context.Context, msg string, args ...any) {
	l.Logger.ErrorContext(ctx, msg, args...)
}
