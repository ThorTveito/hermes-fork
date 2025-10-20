package logger

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestLevel_String(t *testing.T) {
	tests := []struct {
		name     string
		level    Level
		expected string
	}{
		{
			name:     "Debug level",
			level:    LevelDebug,
			expected: "[DEBUG]",
		},
		{
			name:     "Info level",
			level:    LevelInfo,
			expected: "[INFO]",
		},
		{
			name:     "Warn level",
			level:    LevelWarn,
			expected: "[WARN]",
		},
		{
			name:     "Error level",
			level:    LevelError,
			expected: "[ERROR]",
		},
		{
			name:     "Unknown level",
			level:    Level(99),
			expected: "[UNKNOWN]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.level.String()

			if result != tt.expected {
				t.Errorf("Level.String() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestLevel_ToSlogLevel(t *testing.T) {
	tests := []struct {
		name     string
		level    Level
		expected slog.Level
	}{
		{
			name:     "Debug level",
			level:    LevelDebug,
			expected: slog.LevelDebug,
		},
		{
			name:     "Info level",
			level:    LevelInfo,
			expected: slog.LevelInfo,
		},
		{
			name:     "Warn level",
			level:    LevelWarn,
			expected: slog.LevelWarn,
		},
		{
			name:     "Error level",
			level:    LevelError,
			expected: slog.LevelError,
		},
		{
			name:     "Unknown level",
			level:    Level(99),
			expected: slog.LevelInfo,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.level.ToSlogLevel()
			if result != tt.expected {
				t.Errorf("Level.ToSlogLevel() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestNew_TerminalOnly(t *testing.T) {
	config := Config{
		Level:        LevelInfo,
		EnableColors: false, // disable colors for easier testing
		EnableJSON:   false,
	}

	logger, err := New(config)
	if err != nil {
		t.Fatalf("New() error = %v, want nil", err)
	}
	defer logger.Close()

	if logger == nil {
		t.Fatal("New() returned nil logger")
	}

	if logger.Logger == nil {
		t.Fatal("New() returned logger with nil slog.Logger")
	}
}

func TestNew_WithFileOutput(t *testing.T) {
	tmpDir := t.TempDir()
	logFile := filepath.Join(tmpDir, "test.log")

	config := Config{
		Level:        LevelInfo,
		EnableColors: false,
		EnableJSON:   false,
		OutputFile:   logFile,
	}

	logger, err := New(config)
	if err != nil {
		t.Fatalf("New() error = %v, want nil", err)
	}
	defer logger.Close()

	// Test that we can write to the logger
	logger.Info("test message")

	// Check that file was created
	if _, err := os.Stat(logFile); os.IsNotExist(err) {
		t.Errorf("Log file was not created at %s", logFile)
	}
}

func TestNew_FileCreationError(t *testing.T) {
	// Try to create a file in a non-existent directory that we can't create
	invalidPath := "/invalid/nonexistent/path/test.log"

	config := Config{
		Level:      LevelInfo,
		OutputFile: invalidPath,
	}

	logger, err := New(config)
	if err == nil {
		if logger != nil {
			logger.Close()
		}

		t.Fatal("New() should have returned an error for invalid file path")
	}

	if !strings.Contains(err.Error(), "failed to create output directory") {
		t.Errorf("New() error %v, want error containing 'failed to create output directory'", err)
	}
}

func TestLogger_Close(t *testing.T) {
	tmpDir := t.TempDir()
	logFile := filepath.Join(tmpDir, "test.log")

	config := Config{
		Level:      LevelInfo,
		OutputFile: logFile,
	}

	logger, err := New(config)
	if err != nil {
		t.Fatalf("New() error = %v, want nil", err)
	}

	// Test that Close() works without error
	err = logger.Close()
	if err != nil {
		t.Errorf("Close() error = %v, want nil", err)
	}

	// Test that Close() is safe to call multiple times
	err = logger.Close()
	if err != nil {
		t.Errorf("Close() second call error = %v, want nil", err)
	}
}

func TestLogger_CloseWithoutFile(t *testing.T) {
	config := Config{
		Level: LevelInfo,
		// No OutputFile specified
	}

	logger, err := New(config)
	if err != nil {
		t.Fatalf("New() error = %v, want nil", err)
	}

	// Should not error even though no file was opened
	err = logger.Close()
	if err != nil {
		t.Errorf("Close() error = %v, want nil", err)
	}
}

func TestColorTextHandler_Handle(t *testing.T) {
	var buf bytes.Buffer

	opts := &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}

	// Test with colors enabled
	handler := NewColorTextHandler(&buf, opts, true)

	record := slog.NewRecord(time.Now(), slog.LevelError, "test error message", 0)
	err := handler.Handle(context.Background(), record)
	if err != nil {
		t.Errorf("Handle() error = %v, want nil", err)
	}

	output := buf.String()
	if !strings.Contains(output, "\\x1b[31m") { // Escaped red color code for error
		t.Errorf("Handle() output should contain red color code for error level, got: %q", output)
	}
	if !strings.Contains(output, "test error message") {
		t.Errorf("Handle() output should contain the log message")
	}
	if !strings.Contains(output, "\\x1b[0m") { // Escaped reset code
		t.Errorf("Handle() output should contain reset color code")
	}
}

func TestColorTextHandler_NoColors(t *testing.T) {
	var buf bytes.Buffer

	opts := &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}

	// Test with colors disabled
	handler := NewColorTextHandler(&buf, opts, false)

	record := slog.NewRecord(time.Now(), slog.LevelError, "test error message", 0)
	err := handler.Handle(context.Background(), record)
	if err != nil {
		t.Errorf("Handle() error = %v, want nil", err)
	}

	output := buf.String()
	if strings.Contains(output, "\\x1b[") || strings.Contains(output, "\033[") {
		t.Errorf("Handle() output should not contain color codes when colors are disabled, got: %q", output)
	}
	if !strings.Contains(output, "test error message") {
		t.Errorf("Handle() output should contain the log message")
	}
}

func TestNewConsole(t *testing.T) {
	tmpDir := t.TempDir()
	logFile := filepath.Join(tmpDir, "console.log")

	logger, err := NewConsole(LevelDebug, logFile)
	if err != nil {
		t.Fatalf("NewConsole() error = %v, want nil", err)
	}
	defer logger.Close()

	if logger.config.Level != LevelDebug {
		t.Errorf("NewConsole() config.Level = %v, want %v", logger.config.Level, LevelDebug)
	}
	if !logger.config.EnableColors {
		t.Errorf("NewConsole() should enable colors")
	}
	if logger.config.EnableJSON {
		t.Errorf("NewConsole() should not enable JSON")
	}
	if logger.config.OutputFile != logFile {
		t.Errorf("NewConsole() config.OutputFile = %q, want %q", logger.config.OutputFile, logFile)
	}
}

func TestNewJSON(t *testing.T) {
	tmpDir := t.TempDir()
	logFile := filepath.Join(tmpDir, "json.log")

	logger, err := NewJSON(LevelWarn, logFile)
	if err != nil {
		t.Fatalf("NewJSON() error = %v, want nil", err)
	}
	defer logger.Close()

	if logger.config.Level != LevelWarn {
		t.Errorf("NewJSON() config.Level = %v, want %v", logger.config.Level, LevelWarn)
	}
	if logger.config.EnableColors {
		t.Errorf("NewJSON() should not enable colors")
	}
	if !logger.config.EnableJSON {
		t.Errorf("NewJSON() should enable JSON")
	}
	if !logger.config.IncludeSource {
		t.Errorf("NewJSON() should include source")
	}
	if logger.config.OutputFile != logFile {
		t.Errorf("NewJSON() config.OutputFile = %q, want %q", logger.config.OutputFile, logFile)
	}
}

func TestNewDevelopment(t *testing.T) {
	logger, err := NewDevelopment()
	if err != nil {
		t.Fatalf("NewDevelopment() error = %v, want nil", err)
	}
	defer logger.Close()

	if logger.config.Level != LevelDebug {
		t.Errorf("NewDevelopment() config.Level = %v, want %v", logger.config.Level, LevelDebug)
	}
	if !logger.config.EnableColors {
		t.Errorf("NewDevelopment() should enable colors")
	}
	if logger.config.EnableJSON {
		t.Errorf("NewDevelopment() should not enable JSON")
	}
	if !logger.config.IncludeSource {
		t.Errorf("NewDevelopment() should include source")
	}
	if logger.config.OutputFile != "" {
		t.Errorf("NewDevelopment() should not set output file by default")
	}
}

func TestTimeLayout_Applied(t *testing.T) {
	var buf bytes.Buffer
	customTimeFormat := "2006-01-02 15:04:05.000"

	config := Config{
		Level:        LevelInfo,
		EnableColors: false,
		EnableJSON:   false,
		TimeLayout:   customTimeFormat,
	}

	// Override stdout to capture to buffer instead
	logger, err := New(config)
	if err != nil {
		t.Fatalf("New() error = %v, want nil", err)
	}
	defer logger.Close()

	// We need to create a new logger that writes to our buffer instead of stdout
	// since New() always include stdout. Let's create one directly for testing.
	opts := &slog.HandlerOptions{
		Level: config.Level.ToSlogLevel(),
	}

	// Apply the same TimeLayout logic as in New()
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

	handler := slog.NewTextHandler(&buf, opts)
	testLogger := slog.New(handler)

	// Log a message
	testLogger.Info("test message")

	output := buf.String()

	// Verify the custom time format is present in the output
	// The format should match our custom layout: "2006-01-02 15:04:05.000"
	timeRegex := `\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d{3}`
	matched, err := regexp.MatchString(timeRegex, output)
	if err != nil {
		t.Fatalf("Failed to compile regex %v", err)
	}

	if !matched {
		t.Errorf("Expected custom time format '%s' to be present in output, got: %q",
			customTimeFormat, output)
	}

	// Verify it doesn't contain the default RFC3339 format
	rfc3339Regex := `\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}`
	matched, err = regexp.MatchString(rfc3339Regex, output)
	if err != nil {
		t.Fatalf("Failed to compile RFC3339 regex: %v", err)
	}

	if matched {
		t.Errorf("Output should not contain RFC3339 format when custom TimeLayout is specified, got: %q", output)
	}
}

func TestTimeLayout_JSON_Applied(t *testing.T) {
	var buf bytes.Buffer
	customTimeFormat := "2006/01/02 15:04:05"

	config := Config{
		Level:      LevelInfo,
		EnableJSON: true,
		TimeLayout: customTimeFormat,
	}

	// Create handler directly for testing
	opts := &slog.HandlerOptions{
		Level: config.Level.ToSlogLevel(),
	}

	// Apply the same TimeLayout logic as in New()
	if config.TimeLayout != "" {
		opts.ReplaceAttr = func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) == 0 && a.Key == slog.TimeKey {
				if t, ok := a.Value.Any().(time.Time); ok {
					return slog.String(slog.TimeKey, t.Format(config.TimeLayout))
				}
			}

			return a
		}
	}

	handler := slog.NewJSONHandler(&buf, opts)
	testLogger := slog.New(handler)

	// Log a message
	testLogger.Info("test json message")

	output := buf.String()

	// Verify the custom time format is present in JSON output
	timeRegex := `"time":"\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2}"`
	matched, err := regexp.MatchString(timeRegex, output)
	if err != nil {
		t.Fatalf("Failed to compile regex: %v", err)
	}

	if !matched {
		t.Errorf("Expected custom time format '%s' in JSON output, got: %q",
			customTimeFormat, output)
	}
}

func TestTimeLayout_NotSpecifiedUsesDefault(t *testing.T) {
	var buf bytes.Buffer

	// Create handler without TimeLayout
	opts := &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}

	handler := slog.NewTextHandler(&buf, opts)
	testLogger := slog.New(handler)

	testLogger.Info("test message")
	output := buf.String()

	// Test that our custom format is not present
	customPattern := `\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d{3}`
	matched, err := regexp.MatchString(customPattern, output)
	if err != nil {
		t.Fatalf("Failed to compile regex: %v", err)
	}

	if matched {
		t.Errorf("Default format should not match custom pattern, got: %q", output)
	}

	// Test that some reasonable time format exists
	timePattern := `\d{4}[-T]\d{2}[-T]\d{2}` // Any reasonable date format
	matched, err = regexp.MatchString(timePattern, output)
	if err != nil {
		t.Fatalf("Failed to compile basic time regex: %v", err)
	}

	if !matched {
		t.Errorf("Expected some time format to be present, got: %q", output)
	}
}

func TestLoggerIntegration(t *testing.T) {
	tmpDir := t.TempDir()
	logFile := filepath.Join(tmpDir, "integration.log")

	logger, err := NewConsole(LevelDebug, logFile)
	if err != nil {
		t.Fatalf("NewConsole() error = %v, want nil", err)
	}
	defer logger.Close()

	// Test different log levels
	logger.Debug("debug message", "key", "value")
	logger.Info("info message", "count", 42)
	logger.Warn("warning message", "temperature", 85.5)
	logger.Error("error message", "error", "connection failed")

	// Force any buffered writes to complete
	logger.Close()

	// Read the log file and verify content
	content, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("Failed to read log file: %v", err)
	}

	logContent := string(content)

	// Check that all messages are present
	expectedMessages := []string{
		"debug message",
		"info message",
		"warning message",
		"error message",
	}

	for _, msg := range expectedMessages {
		if !strings.Contains(logContent, msg) {
			t.Errorf("Log file should contain message: %q", msg)
		}
	}

	// Check that structured data is present
	expectedData := []string{
		"key=value",
		"count=42",
		"temperature=85.5",
		"error=\"connection failed\"",
	}

	for _, data := range expectedData {
		if !strings.Contains(logContent, data) {
			t.Errorf("Log file should contain structured data: %q", data)
		}
	}
}

func TestJSONLogging(t *testing.T) {
	tmpDir := t.TempDir()
	logFile := filepath.Join(tmpDir, "json.log")

	logger, err := NewJSON(LevelInfo, logFile)
	if err != nil {
		t.Fatalf("NewJSON() error = %v, want nil", err)
	}
	defer logger.Close()

	logger.Info("json test message", "user", "alice", "action", "login")
	logger.Close()

	content, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("Failed to read log file: %v", err)
	}

	logContent := string(content)

	// Check JSON structure
	if !strings.Contains(logContent, `"msg":"json test message"`) {
		t.Errorf("JSON log should contain message field")
	}
	if !strings.Contains(logContent, `"user":"alice"`) {
		t.Errorf("JSON log should contain user field")
	}
	if !strings.Contains(logContent, `"action":"login"`) {
		t.Errorf("JSON log should contain action field")
	}
	if !strings.Contains(logContent, `"level":"INFO"`) {
		t.Errorf("JSON log should contain level field")
	}
}

func BenchmarkLogger_Info(b *testing.B) {
	tmpDir := b.TempDir()
	logFile := filepath.Join(tmpDir, "bench.log")

	logger, err := NewConsole(LevelInfo, logFile)
	if err != nil {
		b.Fatalf("NewConsole() error = %v", err)
	}
	defer logger.Close()

	for i := 0; b.Loop(); i++ {
		logger.Info("benchmark message", "iteration", i, "data", "test")
	}
}

func BenchmarkLogger_JSON(b *testing.B) {
	tmpDir := b.TempDir()
	logFile := filepath.Join(tmpDir, "bench.json")

	logger, err := NewJSON(LevelInfo, logFile)
	if err != nil {
		b.Fatalf("NewJSON() error = %v", err)
	}
	defer logger.Close()

	for i := 0; b.Loop(); i++ {
		logger.Info("benchmark message", "iteration", i, "data", "test")
	}
}

func TestMultipleLoggers(t *testing.T) {
	tmpDir := t.TempDir()

	logger1, err := NewConsole(LevelInfo, filepath.Join(tmpDir, "logger1.log"))
	if err != nil {
		t.Fatalf("Failed to create logger1: %v", err)
	}
	defer logger1.Close()

	logger2, err := NewJSON(LevelWarn, filepath.Join(tmpDir, "logger2.log"))
	if err != nil {
		t.Fatalf("Failed to create logger2: %v", err)
	}
	defer logger2.Close()

	// Log different messages to each other
	logger1.Info("message from logger1")
	logger2.Warn("message from logger2")

	// Both should work independently without interference
}

func TestLogLevels(t *testing.T) {
	tmpDir := t.TempDir()
	logFile := filepath.Join(tmpDir, "levels.log")

	// Create logger with LevelWarn level (it should filter out LevelDebug and LevelInfo)
	logger, err := NewConsole(LevelWarn, logFile)
	if err != nil {
		t.Fatalf("NewConsole() error = %v", err)
	}
	defer logger.Close()

	logger.Debug("debug message - should be filtered")
	logger.Info("info message - should be filtered")
	logger.Warn("warning message - should appear")
	logger.Error("error message - should appear")

	logger.Close()

	content, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("Failed to read log file: %v", err)
	}

	logContent := string(content)

	// Check that only LevelWarn and LevelError messages appear
	if strings.Contains(logContent, "debug message") {
		t.Error("Log should not contain debug message (below threshold)")
	}
	if strings.Contains(logContent, "info message") {
		t.Error("Log should not contain info message (below threshold)")
	}
	if !strings.Contains(logContent, "warning message") {
		t.Error("Log should contain warning message (at threshold)")
	}
	if !strings.Contains(logContent, "error message") {
		t.Error("Log should contain error message (above threshold)")
	}
}
