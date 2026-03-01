package output

import (
	"time"

	"eventstream-hub/internal/models"
)

// Writer defines the interface for all output format writers
type Writer interface {
	// WriteHeader writes the header/schema information
	WriteHeader() error

	// WriteEvent writes a single event to the output
	WriteEvent(event *models.Event) error

	// Flush ensures all data is written
	Flush() error

	// Close closes the writer and underlying file
	Close() error
}

// Factory creates format-specific writers
type Factory interface {
	// CreateWriter creates a new writer for the given file path
	CreateWriter(filePath string, startTime, endTime time.Time) (Writer, error)

	// GetFileExtension returns the file extension for this format
	GetFileExtension() string
}
