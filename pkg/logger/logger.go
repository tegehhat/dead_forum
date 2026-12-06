package logger

import (
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

type Logger struct {
	*slog.Logger
}

func New(level string) *Logger {
	var handler slog.Handler

	logLevel := parseLevel(level)

	handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level:     logLevel,
		AddSource: true,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			// Приводим время к единому стандарту RFC3339Nano в UTC
			if a.Key == slog.TimeKey && len(groups) == 0 {
				if t, ok := a.Value.Any().(time.Time); ok {
					return slog.String("timestamp", t.UTC().Format(time.RFC3339Nano))
				}
			}

			// Переименовываем стандартный ключ "msg" в "message" (стандарт для ELK / Datadog / Loki)
			if a.Key == slog.MessageKey && len(groups) == 0 {
				a.Key = "message"
			}

			// Сокращаем полный путь к файлу до "dir/file.go:line", чтобы не засорять JSON
			if a.Key == slog.SourceKey && len(groups) == 0 {
				if src, ok := a.Value.Any().(*slog.Source); ok {
					shortFile := filepath.Join(filepath.Base(filepath.Dir(src.File)), filepath.Base(src.File))
					return slog.String("source", shortFile+":"+strconv.Itoa(src.Line))
				}
			}

			return a
		},
	})

	logger := &Logger{
		slog.New(handler),
	}

	return logger
}

func parseLevel(level string) slog.Level {
	var slogLevel slog.Level
	switch level {
	case "debug":
		slogLevel = slog.LevelDebug
	case "info":
		slogLevel = slog.LevelInfo
	case "warn":
		slogLevel = slog.LevelWarn
	case "error":
		slogLevel = slog.LevelError
	default:
		slogLevel = slog.LevelDebug
	}

	return slogLevel
}
