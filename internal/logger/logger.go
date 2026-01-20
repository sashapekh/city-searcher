package logger

import (
	"context"
	"log/slog"
	"os"

	"github.com/grafana/loki-client-go/loki"
	slogloki "github.com/samber/slog-loki/v3"
	"github.com/sashapekh/city-searcher/internal/config"
)

type Logger struct {
	*slog.Logger
	lokiClient *loki.Client
}

func NewLogger(cfg config.LoggerConfig) (*Logger, error) {
	var level slog.Level

	switch cfg.Level {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}

	lokiConfig, err := loki.NewDefaultConfig(cfg.LokiURL)
	if err != nil {
		return nil, err
	}

	lokiClient, err := loki.New(lokiConfig)

	if err != nil {
		return nil, err
	}

	consoleHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level:     level,
		AddSource: true,
	})

	lokiHandler := slogloki.Option{
		Level:  level,
		Client: lokiClient,
	}.NewLokiHandler()

	multiHandler := NewMultiHandler(consoleHandler, lokiHandler)

	logger := slog.New(multiHandler).
		With("app", cfg.AppName).
		With("env", cfg.Environment)

	return &Logger{
		Logger:     logger,
		lokiClient: lokiClient,
	}, nil
}

func (l *Logger) Close() {
	if l.lokiClient != nil {
		l.lokiClient.Stop()
	}
}

func (l *Logger) WithContext(ctx context.Context, attrs ...any) *slog.Logger {
	return l.With(attrs...)
}

type MultiHandler struct {
	handlers []slog.Handler
}

func NewMultiHandler(handlers ...slog.Handler) *MultiHandler {
	return &MultiHandler{
		handlers: handlers,
	}
}

func (h *MultiHandler) Enabled(ctx context.Context, level slog.Level) bool {
	for _, handler := range h.handlers {
		if handler.Enabled(ctx, level) {
			return true
		}
	}
	return false
}

func (h *MultiHandler) Handle(ctx context.Context, record slog.Record) error {
	for _, handler := range h.handlers {
		if handler.Enabled(ctx, record.Level) {
			if err := handler.Handle(ctx, record); err != nil {
				return err
			}
		}
	}

	return nil
}

func (h *MultiHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	newHandlers := make([]slog.Handler, len(h.handlers))

	for i, handler := range h.handlers {
		newHandlers[i] = handler.WithAttrs(attrs)
	}

	return NewMultiHandler(newHandlers...)
}

func (h *MultiHandler) WithGroup(name string) slog.Handler {
	newHandlers := make([]slog.Handler, len(h.handlers))
	for i, handler := range h.handlers {
		newHandlers[i] = handler.WithGroup(name)
	}

	return NewMultiHandler(newHandlers...)
}
