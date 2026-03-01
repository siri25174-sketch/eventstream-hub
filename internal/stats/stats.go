package stats

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"eventstream-hub/internal/config"
)

type Stats struct {
	TotalEvents    int64     `json:"total_events"`
	TotalFiles     int       `json:"total_files"`
	OpenFiles      int       `json:"open_files"`
	LastEventTime  time.Time `json:"last_event_time"`
	DataDirSize    int64     `json:"data_dir_size_bytes"`
	mu             sync.RWMutex
	config         *config.Config
	eventCount     int64
	lastEvent      time.Time
}

func NewStats(cfg *config.Config) *Stats {
	return &Stats{
		config:        cfg,
		TotalEvents:   0,
		TotalFiles:    0,
		OpenFiles:     0,
		LastEventTime: time.Time{},
		DataDirSize:    0,
	}
}

func (s *Stats) RecordEvent() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.eventCount++
	s.lastEvent = time.Now()
}

func (s *Stats) UpdateOpenFiles(count int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.OpenFiles = count
}

func (s *Stats) GetStats() Stats {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Count files in data directory
	totalFiles, dataSize := s.countFiles()

	return Stats{
		TotalEvents:   s.eventCount,
		TotalFiles:    totalFiles,
		OpenFiles:     s.OpenFiles,
		LastEventTime: s.lastEvent,
		DataDirSize:   dataSize,
	}
}

func (s *Stats) countFiles() (int, int64) {
	var count int
	var totalSize int64

	entries, err := os.ReadDir(s.config.DataDir)
	if err != nil {
		return 0, 0
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			info, err := entry.Info()
			if err == nil {
				count++
				totalSize += info.Size()
			}
		}
	}

	return count, totalSize
}

func (s *Stats) CountEventsInFile(filename string) (int, error) {
	filepath := filepath.Join(s.config.DataDir, filename)
	file, err := os.Open(filepath)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return 0, err
	}

	// Subtract 1 for header
	if len(records) > 0 {
		return len(records) - 1, nil
	}
	return 0, nil
}

type FileInfo struct {
	Name         string    `json:"name"`
	Size         int64     `json:"size"`
	EventCount   int       `json:"event_count"`
	ModifiedTime time.Time `json:"modified_time"`
	TimeRange    string    `json:"time_range"`
}

func (s *Stats) ListFiles() ([]FileInfo, error) {
	entries, err := os.ReadDir(s.config.DataDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read data directory: %w", err)
	}

	var files []FileInfo
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		eventCount, _ := s.CountEventsInFile(entry.Name())
		timeRange := extractTimeRange(entry.Name())

		files = append(files, FileInfo{
			Name:         entry.Name(),
			Size:         info.Size(),
			EventCount:   eventCount,
			ModifiedTime: info.ModTime(),
			TimeRange:    timeRange,
		})
	}

	return files, nil
}

func extractTimeRange(filename string) string {
	// Extract time range from filename like "2024-07-07T00-35-00_to_2024-07-07T00-40-00.csv"
	// Return a readable format
	if len(filename) < 19 {
		return filename
	}
	
	start := filename[:19]
	end := ""
	if len(filename) > 24 {
		endIdx := 24
		if len(filename) > 40 {
			endIdx = 40
		}
		end = filename[23:endIdx]
	}
	
	if end != "" {
		return fmt.Sprintf("%s to %s", formatTime(start), formatTime(end))
	}
	return formatTime(start)
}

func formatTime(s string) string {
	// Convert "2024-07-07T00-35-00" to "2024-07-07 00:35:00"
	if len(s) >= 19 {
		return s[:10] + " " + s[11:13] + ":" + s[14:16] + ":" + s[17:19]
	}
	return s
}

