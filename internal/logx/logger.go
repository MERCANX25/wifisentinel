package logx

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
)

// Options configures the application logger.
type Options struct {
	LogPath       string
	MaxBytes      int64
	MaxFiles      int
	Level         string
	JSON          bool
	Version       string
	OS            string
	Arch          string
	Console       bool
	ConsoleWriter io.Writer
}

// LogLevel represents the verbosity of logging.
type LogLevel int

const (
	LevelDebug LogLevel = iota
	LevelInfo
	LevelWarn
	LevelError
)

func (l LogLevel) String() string {
	switch l {
	case LevelDebug:
		return "debug"
	case LevelInfo:
		return "info"
	case LevelWarn:
		return "warn"
	case LevelError:
		return "error"
	default:
		return "info"
	}
}

func ParseLevel(s string) (LogLevel, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return LevelDebug, nil
	case "info":
		return LevelInfo, nil
	case "warn":
		return LevelWarn, nil
	case "error":
		return LevelError, nil
	default:
		return LevelInfo, fmt.Errorf("unknown log level %q", s)
	}
}

func slogLevel(l LogLevel) slog.Level {
	switch l {
	case LevelDebug:
		return slog.LevelDebug
	case LevelWarn:
		return slog.LevelWarn
	case LevelError:
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// New creates a new application logger. Returns the logger and a closer.
func New(opts Options) (*slog.Logger, io.Closer, error) {
	if opts.LogPath == "" {
		return nil, nil, fmt.Errorf("empty log path")
	}
	if opts.MaxFiles <= 0 {
		opts.MaxFiles = 5
	}
	if opts.MaxBytes <= 0 {
		opts.MaxBytes = 2 * 1024 * 1024
	}

	rotator, err := NewRotatingWriter(opts.LogPath, opts.MaxBytes, opts.MaxFiles)
	if err != nil {
		return nil, nil, err
	}

	level, err := ParseLevel(opts.Level)
	if err != nil {
		rotator.Close()
		return nil, nil, err
	}

	var out io.Writer = rotator
	if opts.Console {
		console := opts.ConsoleWriter
		if console == nil {
			console = os.Stderr
		}
		out = io.MultiWriter(rotator, console)
	}

	var levelVar slog.LevelVar
	levelVar.Set(slogLevel(level))

	handlerOpts := &slog.HandlerOptions{
		Level: &levelVar,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) == 0 && a.Key == slog.TimeKey {
				a.Value = slog.StringValue(a.Value.Time().Format("2006-01-02T15:04:05Z07:00"))
			}
			return a
		},
	}

	var handler slog.Handler
	if opts.JSON {
		handler = slog.NewJSONHandler(out, handlerOpts)
	} else {
		handler = slog.NewTextHandler(out, handlerOpts)
	}

	logger := slog.New(handler).With(
		slog.String("version", opts.Version),
		slog.String("os", opts.OS),
		slog.String("arch", opts.Arch),
	)
	return logger, rotator, nil
}

// Discard returns a logger that writes nowhere (useful for tests).
func Discard() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }
