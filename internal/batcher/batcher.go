package batcher

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"eventstream-hub/internal/config"
	"eventstream-hub/internal/models"
	"eventstream-hub/internal/output"
)

type BatchFile struct {
	writer    output.Writer
	startKey  string
	startTime time.Time
	endTime   time.Time
	mu        sync.Mutex
}

type Batcher struct {
	config         *config.Config
	outputFactory  output.Factory
	files          map[string]*BatchFile
	mu             sync.RWMutex
	lastFlushCheck time.Time
}

func NewBatcher(cfg *config.Config) (*Batcher, error) {
	// Ensure data directory exists
	if err := os.MkdirAll(cfg.DataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	// Get output format factory
	factory, err := output.GetFactory(cfg.OutputFormat)
	if err != nil {
		return nil, fmt.Errorf("failed to get output factory: %w", err)
	}

	b := &Batcher{
		config:         cfg,
		outputFactory:  factory,
		files:          make(map[string]*BatchFile),
		lastFlushCheck: time.Now(),
	}

	// Start background flusher
	go b.backgroundFlusher()

	return b, nil
}

func (b *Batcher) ProcessEvents(events []*models.Event) error {
	for _, event := range events {
		if err := b.writeEvent(event); err != nil {
			return fmt.Errorf("failed to write event: %w", err)
		}
	}
	return nil
}

func (b *Batcher) writeEvent(event *models.Event) error {
	key := event.GetBatchKey(b.config.BatchInterval)

	b.mu.Lock()
	defer b.mu.Unlock()

	bf, exists := b.files[key]
	if !exists {
		var err error
		bf, err = b.createBatchFile(key, event.Time)
		if err != nil {
			return err
		}
		b.files[key] = bf

		// Write header for new file
		if err := bf.writer.WriteHeader(); err != nil {
			bf.writer.Close()
			delete(b.files, key)
			return fmt.Errorf("failed to write header: %w", err)
		}
	}

	bf.mu.Lock()
	defer bf.mu.Unlock()

	// Check if this event still belongs to this file
	if event.Time.After(bf.endTime) {
		// Event is beyond this file's interval, close it and create new
		bf.writer.Close()
		delete(b.files, key)

		// Recursively try again
		return b.writeEvent(event)
	}

	// Write the event
	if err := bf.writer.WriteEvent(event); err != nil {
		return fmt.Errorf("failed to write event: %w", err)
	}

	return nil
}

func (b *Batcher) createBatchFile(key string, eventTime time.Time) (*BatchFile, error) {
	startTime := eventTime.Truncate(b.config.BatchInterval)
	endTime := startTime.Add(b.config.BatchInterval)

	filename := fmt.Sprintf("%s_to_%s%s",
		startTime.Format("2006-01-02T15-04-05"),
		endTime.Format("2006-01-02T15-04-05"),
		b.outputFactory.GetFileExtension())

	filepath := filepath.Join(b.config.DataDir, filename)

	writer, err := b.outputFactory.CreateWriter(filepath, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to create writer: %w", err)
	}

	return &BatchFile{
		writer:    writer,
		startKey:  key,
		startTime: startTime,
		endTime:   endTime,
	}, nil
}

func (b *Batcher) backgroundFlusher() {
	ticker := time.NewTicker(b.config.FlushCheckInterval)
	defer ticker.Stop()

	for range ticker.C {
		b.flushClosedIntervals()
	}
}

func (b *Batcher) flushClosedIntervals() {
	now := time.Now()

	b.mu.Lock()
	defer b.mu.Unlock()

	for key, bf := range b.files {
		bf.mu.Lock()

		// If the interval has passed, close and archive the file
		if now.After(bf.endTime) {
			bf.writer.Flush()
			bf.writer.Close()
			delete(b.files, key)
			fmt.Printf("Closed batch file: %s (interval ended at %s)\n",
				key, bf.endTime.Format(time.RFC3339))
		}

		bf.mu.Unlock()
	}
}

// GetOpenFileCount returns the number of currently open batch files
func (b *Batcher) GetOpenFileCount() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.files)
}

// Close closes all open files
func (b *Batcher) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	var lastErr error
	for key, bf := range b.files {
		bf.mu.Lock()
		if err := bf.writer.Flush(); err != nil {
			lastErr = err
		}
		if err := bf.writer.Close(); err != nil {
			lastErr = err
		}
		delete(b.files, key)
		fmt.Printf("Force closed batch file on shutdown: %s\n", key)
		bf.mu.Unlock()
	}
	return lastErr
}
