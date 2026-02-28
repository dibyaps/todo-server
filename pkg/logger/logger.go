package logger 

import (
	"io"
	"log/slog"
	"os"
)

// Logger warps slog.Logger so we can control it in one place

type Logger struct {
	*slog.Logger
}

// New creates a logger that writes to both terminal and file
func New(loglevel string, logFile string) (*Logger, error) {
	// Create log directory if it doesn't exist
	if err := os.MkdirAll("logs", os.ModePerm); err != nil {
		return nil, err
	}
	
	// Open or create log logFile
	file, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}
	
	// Parse log loglevel
	var level slog.Level
	switch loglevel {
	case "debug":
		level = slog.LevelDebug
	case "info":
		level = slog.LevelInfo
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}
	
	// Write to terminal AND file simultaneously
	multi := io.MultiWriter(os.Stdout, file)
	
	handler := slog.NewJSONHandler(multi, &slog.HandlerOptions{
		Level: level,
		AddSource: true, // shows file name and line number
		
	})
	
	l := slog.New(handler)
	
	// Set as default so slog.Infor() works anywhere
	slog.SetDefault(l)
	
	return &Logger{l}, nil
	
	
	
	
}