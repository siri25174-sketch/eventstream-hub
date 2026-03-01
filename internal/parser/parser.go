package parser

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"

	"eventstream-hub/internal/models"
)

type Parser struct {
	reader *bufio.Reader
}

func NewParser(r io.Reader) *Parser {
	return &Parser{
		reader: bufio.NewReader(r),
	}
}

// ParseEvents parses newline-delimited JSON events from the reader
// Uses streaming to handle large payloads without loading everything into memory
func (p *Parser) ParseEvents() ([]*models.Event, error) {
	var events []*models.Event

	for {
		line, err := p.reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, fmt.Errorf("failed to read line: %w", err)
		}

		// Skip empty lines
		line = trimNewline(line)
		if line == "" {
			continue
		}

		event, err := parseEvent(line)
		if err != nil {
			return nil, fmt.Errorf("failed to parse event at line %d: %w", len(events)+1, err)
		}

		events = append(events, event)
	}

	return events, nil
}

func trimNewline(s string) string {
	if len(s) > 0 && s[len(s)-1] == '\n' {
		s = s[:len(s)-1]
	}
	if len(s) > 0 && s[len(s)-1] == '\r' {
		s = s[:len(s)-1]
	}
	return s
}

func parseEvent(line string) (*models.Event, error) {
	var event models.Event
	if err := json.Unmarshal([]byte(line), &event); err != nil {
		return nil, err
	}
	return &event, nil
}
