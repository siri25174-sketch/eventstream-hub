package csv

import (
	"encoding/csv"
	"fmt"
	"os"
	"time"

	"eventstream-hub/internal/models"
	"eventstream-hub/internal/output"
)

const (
	FormatName    = "csv"
	FileExtension = ".csv"
)

func init() {
	output.Register(FormatName, &Factory{})
}

type Factory struct{}

func (f *Factory) CreateWriter(filePath string, startTime, endTime time.Time) (output.Writer, error) {
	// Open file for appending (multiple requests may write to same file)
	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}

	writer := csv.NewWriter(file)

	// Check if file is new (empty)
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, fmt.Errorf("failed to stat file: %w", err)
	}

	needsHeader := info.Size() == 0

	return &Writer{
		file:        file,
		csvWriter:   writer,
		needsHeader: needsHeader,
		startTime:   startTime,
		endTime:     endTime,
	}, nil
}

func (f *Factory) GetFileExtension() string {
	return FileExtension
}

type Writer struct {
	file        *os.File
	csvWriter   *csv.Writer
	needsHeader bool
	startTime   time.Time
	endTime     time.Time
	eventCount  int
}

func (w *Writer) WriteHeader() error {
	if !w.needsHeader {
		return nil // Header already exists
	}

	header := []string{
		"time", "uuid", "id", "active", "email",
		"phone", "description", "credits",
	}

	if err := w.csvWriter.Write(header); err != nil {
		return fmt.Errorf("failed to write header: %w", err)
	}
	w.csvWriter.Flush()
	w.needsHeader = false

	return w.csvWriter.Error()
}

func (w *Writer) WriteEvent(event *models.Event) error {
	record := []string{
		event.Time.Format(time.RFC3339Nano),
		event.UUID,
		fmt.Sprintf("%d", event.ID),
		fmt.Sprintf("%t", event.Active),
		event.Email,
		event.Phone,
		event.Description,
		fmt.Sprintf("%f", event.Credits),
	}

	if err := w.csvWriter.Write(record); err != nil {
		return fmt.Errorf("failed to write event: %w", err)
	}

	w.eventCount++
	return nil
}

func (w *Writer) Flush() error {
	w.csvWriter.Flush()
	return w.csvWriter.Error()
}

func (w *Writer) Close() error {
	w.Flush()
	if w.file != nil {
		return w.file.Close()
	}
	return nil
}
