// Package log provides a lightweight wrapper around log/slog with env-based config.
package log

import (
	"log/slog"
	"os"
	"strings"
	"time"
)

// LevelFromEnv reads LOG_LEVEL (debug|info|warn|error) and returns slog.Level.
func LevelFromEnv() slog.Level {
	raw := strings.ToLower(strings.TrimSpace(os.Getenv("LOG_LEVEL")))
	switch raw {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	case "info", "":
		return slog.LevelInfo
	default:
		return slog.LevelInfo
	}
}

// FormatFromEnv reads LOG_FORMAT (json|text).
func FormatFromEnv() string {
	raw := strings.ToLower(strings.TrimSpace(os.Getenv("LOG_FORMAT")))
	switch raw {
	case "json":
		return "json"
	case "text", "":
		return "text"
	default:
		return "text"
	}
}

// New creates a new slog.Logger.
func New(level slog.Level, format string) *slog.Logger {
	opts := &slog.HandlerOptions{
		Level:       level,
		AddSource:   level <= slog.LevelDebug,
		ReplaceAttr: defaultReplaceAttr,
	}
	var h slog.Handler
	if strings.ToLower(format) == "json" {
		h = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		h = slog.NewTextHandler(os.Stdout, opts)
	}
	return slog.New(h)
}

func defaultReplaceAttr(groups []string, a slog.Attr) slog.Attr {
	if a.Key == slog.TimeKey {
		t := a.Value.Time()
		a.Value = slog.StringValue(t.UTC().Format(time.RFC3339Nano))
	}
	return a
}

// InitDefault installs a default logger using env.
func InitDefault() *slog.Logger {
	l := New(LevelFromEnv(), FormatFromEnv())
	slog.SetDefault(l)
	return l
}

func L() *slog.Logger                    { return slog.Default() }
func With(args ...any) *slog.Logger      { return L().With(args...) }
func WithGroup(name string) *slog.Logger { return L().WithGroup(name) }

func Debug(msg string, args ...any) { L().Debug(msg, args...) }
func Info(msg string, args ...any)  { L().Info(msg, args...) }
func Warn(msg string, args ...any)  { L().Warn(msg, args...) }
func Error(msg string, args ...any) { L().Error(msg, args...) }
