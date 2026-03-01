# EventStream Hub

A self-hosted, lightweight event ingestion and analytics service built with Go. Perfect for developers who want to track and analyze application events locally without relying on cloud services.

## Overview

EventStream Hub receives user events via HTTP, processes them efficiently using streaming techniques, and organizes them into time-batched files. It includes a web dashboard for viewing events, browsing files, and analyzing data - all running locally on your machine.

## Features

- **Streaming Processing**: Handles large payloads efficiently without loading everything into memory
- **Time-based Batching**: Automatically groups events into configurable time intervals (default: 5 minutes)
- **Output Format**: CSV
- **Web Dashboard**: Built-in dashboard to view events, browse files, and see statistics
- **Concurrent Safe**: Thread-safe operations for reliable data processing
- **Docker Ready**: Complete containerization with docker-compose
- **Local Analytics**: View statistics and analyze events without external services
- **Privacy First**: All data stays on your machine

## Use Cases

- Track user events from web applications
- Monitor application behavior and analytics
- Process IoT sensor data
- Aggregate events from microservices
- Development and testing of event-driven systems

## Quick Start

### Using Docker (Recommended)

```bash
docker-compose up
```

The service will be available at `http://localhost:8080`

### Manual Setup

1. **Prerequisites**: Go 1.24 or later

2. **Build and run**:
```bash
go build -o eventstream-hub ./cmd/server
./eventstream-hub
```

3. **Access the dashboard**: Open `http://localhost:8080` in your browser

## API Usage

### Ingest Events

Send POST requests with newline-delimited JSON (NDJSON):

```bash
curl -X POST http://localhost:8080/api/events \
  -H "Content-Type: application/x-ndjson" \
  -d '{"time":"2024-01-01T12:00:00Z","uuid":"123","id":1,"active":true,"email":"user@example.com","phone":"123-456-7890","description":"Event","credits":100.0}
{"time":"2024-01-01T12:00:01Z","uuid":"456","id":2,"active":false,"email":"user2@example.com","phone":"987-654-3210","description":"Another event","credits":50.0}'
```

### API Endpoints

- `POST /api/events` - Ingest new events (NDJSON format)
- `GET /api/events` - Get recent events (for dashboard)
- `GET /api/files` - List all generated files
- `GET /api/files/{filename}` - Download a specific file
- `GET /api/stats` - Get statistics about events and files
- `GET /health` - Health check endpoint
- `GET /` - Web dashboard

## Configuration

Configuration is done via environment variables:

- `PORT` - Server port (default: `8080`)
- `DATA_DIR` - Output directory for files (default: `./data`)
- `OUTPUT_FORMAT` - Output format, e.g. `csv` (default: `csv`)
- `BATCH_INTERVAL_MINUTES` - Time interval for batching (default: `5`)

Example:

```bash
export PORT=3000
export DATA_DIR=/var/data/events
export BATCH_INTERVAL_MINUTES=10
./eventstream-hub
```

## How It Works

1. **Event Ingestion**: Events are received via HTTP POST as newline-delimited JSON
2. **Streaming Parsing**: Events are parsed in a streaming fashion to handle large payloads
3. **Time-based Batching**: Events are grouped into time intervals based on their timestamp
4. **File Management**: Files are kept open until the time interval passes, allowing multiple requests to contribute to the same file
5. **Dashboard**: View events, browse files, and see statistics through the web interface

## Project Structure

```
eventstream-hub/
├── cmd/server/          # Main application entry point
├── internal/
│   ├── api/            # HTTP handlers and routing
│   ├── batcher/        # Time-based batching logic
│   ├── config/         # Configuration management
│   ├── models/         # Data models
│   ├── output/         # Output format implementations
│   ├── parser/         # Streaming JSON parser
│   └── stats/          # Statistics service
├── examples/            # Example scripts
├── Dockerfile
└── docker-compose.yml
```

## Examples

See the [examples](examples/) directory for sample scripts and integration examples in various languages:
- Bash/Shell scripts
- PowerShell scripts
- JavaScript/Node.js
- Python
- Go

## Development

### Building

```bash
go build -o eventstream-hub ./cmd/server
```

### Running Tests

```bash
go test ./...
```

### Docker Build

```bash
docker build -t eventstream-hub .
```

## Contributing

Contributions are welcome! Feel free to open issues or submit pull requests.

## Why I Built This

I needed a simple, self-hosted solution for tracking events from my applications without depending on external services. This tool allows me to keep my data private, analyze it locally, and have full control over the processing pipeline.

## Features in Detail

- **Streaming Processing**: Handles payloads larger than available memory by processing events one at a time
- **Time-based Batching**: Automatically groups events into time windows, keeping files open until the interval passes
- **Web Dashboard**: Beautiful, real-time dashboard to view events, browse files, and see statistics
- **RESTful API**: Clean API for ingesting events and querying data
- **File Management**: Automatic file organization with time-based naming
- **Health Monitoring**: Built-in health check endpoint for monitoring

## Roadmap

Future enhancements planned:
- [ ] Event filtering and search
- [ ] Data compression for old files
- [ ] Export to databases (PostgreSQL, SQLite)
- [ ] Real-time event streaming (WebSocket)
- [ ] Authentication and multi-tenancy
- [ ] Custom event schemas
