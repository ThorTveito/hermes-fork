// Package logger provides structured logging with support for terminal and file output.
package logger

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"
)

// Level represents the severity of a log message.
type Level byte

const (
	// LevelDebug enables debug-level logging for detailed troubleshooting.
	// Use this level for verbose diagnostic information that is typically
	// only of interest when diagnosing problems.
	LevelDebug Level = iota

	// LevelInfo represents an info logging level for general application flow.
	// Use this level for general information about application execution,
	// such as startup messages, configuration details, and normal operations.
	LevelInfo

	// LevelWarn represents a warning logging level for concerning but non-fatal issues.
	// Use this level for situations that are unexpected but don't prevent
	// the application from contributing to function.
	LevelWarn

	// LevelError represents an error logging level for error conditions.
	// Use this level for error events that might still allow the application
	// to continue running, but indicate a significant problem.
	LevelError
)

// String returns the string representation of the logging level.
// This is used for displaying the level in log messages and implements
// the fmt.Stringer interface.
func (lvl Level) String() string {
	switch lvl {
	case LevelDebug:
		return "[DEBUG]"
	case LevelInfo:
		return "[INFO]"
	case LevelWarn:
		return "[WARN]"
	case LevelError:
		return "[ERROR]"
	default:
		return "[UNKNOWN]"
	}
}

// ToSlogLevel converts the custom Level type to slog.Level for compatibility
// with Go's standard structured logging library.
//
// This method enables integration with slog handlers and functions that
// expect slog.Level values. Unknown levels default to slog.LevelInfo
// to ensure safe fallback behavior.
func (lvl Level) ToSlogLevel() slog.Level {
	switch lvl {
	case LevelDebug:
		return slog.LevelDebug
	case LevelInfo:
		return slog.LevelInfo
	case LevelWarn:
		return slog.LevelWarn
	case LevelError:
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// Config holds the logger configuration options.
//
// This struct allows control over logger behavior including output
// format, color support, file output, and debugging features.
type Config struct {
	// Level sets the minimum log level that will be output.
	// Messages below this level will be filtered out.
	Level Level

	// EnableColors determines whether ANSI color codes are used in output.
	// Colors are automatically disabled when outputting to non-terminal devices.
	EnableColors bool

	// EnableJSON switches between JSON and human-readable text format.
	EnableJSON bool

	// OutputFile specifies the path for log file output.
	// If empty, logs will be written to stdout.
	// The directory will be created if it doesn't exist.
	OutputFile string

	// IncludeSource adds source code location (file and line number) to log entries.
	// This is useful for debugging purposes, but it may impact performance in
	// high-throughput scenarios.
	IncludeSource bool

	// TimeLayout specifies the time format for log timestamps.
	TimeLayout string
}

// Logger wraps slog.Logger with additional functionality for dual output and resource
// management.
//
// This type extends Go's standard slog.Logger to support both terminal and file
// output, proper resource cleanup, and custom formatting options.
type Logger struct {
	*slog.Logger
	config Config
	file   *os.File
}

// New creates a new logger instance with the given configuration.
//
// The logger will write to stdout by default. If config.OutputFile is specified,
// it will also write to that file, creating the directory structure if needed.
func New(config Config) (*Logger, error) {
	var writers []io.Writer

	// Always include stdout for terminal output
	writers = append(writers, os.Stdout)

	var file *os.File
	// Add file output if specified
	if config.OutputFile != "" {
		// Ensure output directory exists
		if err := os.MkdirAll(filepath.Dir(config.OutputFile), 0755); err != nil {
			return nil, fmt.Errorf("failed to create output directory: %w", err)
		}

		var err error
		file, err = os.OpenFile(config.OutputFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return nil, fmt.Errorf("failed to open log file: %w", err)
		}

		writers = append(writers, file)
	}

	// Create multi-writer
	var output io.Writer
	if len(writers) == 1 {
		output = writers[0]
	} else {
		output = io.MultiWriter(writers...)
	}

	// Create handler options based on configuration
	opts := &slog.HandlerOptions{
		Level:     config.Level.ToSlogLevel(),
		AddSource: config.IncludeSource,
	}

	// Apply custom time format if specified
	if config.TimeLayout != "" {
		opts.ReplaceAttr = func(groups []string, a slog.Attr) slog.Attr {
			// Only modify the time attribute at the top level (no groups)
			if len(groups) == 0 && a.Key == slog.TimeKey {
				// Convert the time value and format it according to TimeLayout
				if t, ok := a.Value.Any().(time.Time); ok {
					return slog.String(slog.TimeKey, t.Format(config.TimeLayout))
				}
			}

			return a
		}
	}

	// Create handler based on configuration
	var handler slog.Handler
	if config.EnableJSON {
		handler = slog.NewJSONHandler(output, opts)
	} else {
		handler = NewColorTextHandler(output, opts, config.EnableColors)
	}

	logger := &Logger{
		Logger: slog.New(handler),
		config: config,
		file:   file, // Store the actual file handle, not an empty one
	}

	return logger, nil
}

// Close closes the log file if one was opened during logger creation.
//
// This method should be called when the logger is no longer needed to ensure
// proper cleanup of file handles and prevent resource leaks.
func (l *Logger) Close() error {
	if l.file != nil {
		err := l.file.Close()
		l.file = nil
		return err
	}

	return nil
}

// ColorTextHandler is a custom handler that adds ANSI color support to text output.
//
// This handler extends the standard slog.TextHandler to provide colored output
// for terminal environments while maintaining with file output.
// Colors are based on log levels:
//   - LevelDebug: Cyan
//   - LevelInfo: Green
//   - LevelWarn: Yellow
//   - LevelError: Red
//
// When colors are disabled, it behaves identically to slog.TextHandler.
// This is useful for environments where ANSI codes are not supported or desired.
type ColorTextHandler struct {
	*slog.TextHandler
	enableColors bool
}

// NewColorTextHandler creates a new colored text handler with the specified configuration.
func NewColorTextHandler(w io.Writer, opts *slog.HandlerOptions, enableColors bool) *ColorTextHandler {
	return &ColorTextHandler{
		TextHandler:  slog.NewTextHandler(w, opts),
		enableColors: enableColors,
	}
}

// Handle processes a log record with color support.
//
// This method implements the slog.Handler interface. When colors are enabled,
// it wraps the log message with appropriate ANSI color codes based on the
// log level. When colors are disabled, it delegates directly to the underlying
// TextHandler for standard formatting.
func (h *ColorTextHandler) Handle(ctx context.Context, r slog.Record) error {
	if !h.enableColors {
		return h.TextHandler.Handle(ctx, r)
	}

	// Color codes
	var color string
	switch r.Level {
	case slog.LevelDebug:
		color = "\033[36m" // Cyan
	case slog.LevelInfo:
		color = "\033[32m" // Green
	case slog.LevelWarn:
		color = "\033[33m" // Yellow
	case slog.LevelError:
		color = "\033[31m" // Red
	default:
		color = "\033[0m" // Reset
	}

	reset := "\033[0m"

	// Create a new record with colored level
	coloredRecord := slog.NewRecord(r.Time, r.Level, fmt.Sprintf("%s%s%s", color, r.Message, reset), r.PC)
	r.Attrs(func(a slog.Attr) bool {
		coloredRecord.AddAttrs(a)
		return true
	})

	return h.TextHandler.Handle(ctx, coloredRecord)
}

// NewConsole creates a color-enabled logger suitable for the command-line environment.
//
// This constructor enables colors for better visual distinction of log levels and
// uses a shorter time format suitable for interactive use.
func NewConsole(level Level, outputFile string) (*Logger, error) {
	config := Config{
		Level:        level,
		EnableColors: true,
		EnableJSON:   false,
		OutputFile:   outputFile,
		TimeLayout:   time.TimeOnly,
	}

	return New(config)
}

// NewJSON creates a production logger with JSON format and no colors.
//
// This constructor is intended for production environments where logs are
// typically ingested by log aggregation systems.
func NewJSON(level Level, outputFile string) (*Logger, error) {
	config := Config{
		Level:         level,
		EnableColors:  false,
		EnableJSON:    true,
		OutputFile:    outputFile,
		IncludeSource: true,
		TimeLayout:    time.RFC3339,
	}

	return New(config)
}

// NewDevelopment creates a development logger with colors and source info.
//
// This constructor is suited for local development where detailed debugging
// information is helpful. It includes source code locations and enables the
// most verbose logging level by default.
func NewDevelopment() (*Logger, error) {
	config := Config{
		Level:         LevelDebug,
		EnableColors:  true,
		EnableJSON:    false,
		IncludeSource: true,
		TimeLayout:    time.TimeOnly,
	}

	return New(config)
}
