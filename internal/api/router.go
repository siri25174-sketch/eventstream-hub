package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"eventstream-hub/internal/batcher"
	"eventstream-hub/internal/config"
	"eventstream-hub/internal/models"
	"eventstream-hub/internal/parser"
	"eventstream-hub/internal/stats"
)

type Router struct {
	batcher *batcher.Batcher
	stats   *stats.Stats
	config  *config.Config
}

var (
	recentEventsMu sync.RWMutex
	recentEventsList []*models.Event
	maxRecentEvents = 1000
)

func NewRouter(b *batcher.Batcher, s *stats.Stats, cfg *config.Config) *Router {
	return &Router{
		batcher: b,
		stats:   s,
		config:  cfg,
	}
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	path := req.URL.Path

	// Serve static files for dashboard
	if path == "/" || path == "/index.html" {
		r.serveDashboard(w, req)
		return
	}

	// API routes
	if strings.HasPrefix(path, "/api/") {
		r.handleAPI(w, req)
		return
	}

	// Health check
	if path == "/health" {
		r.handleHealth(w, req)
		return
	}

	// 404
	http.NotFound(w, req)
}

func (r *Router) handleAPI(w http.ResponseWriter, req *http.Request) {
	path := req.URL.Path

	switch {
	case path == "/api/events" && req.Method == http.MethodPost:
		r.handlePostEvents(w, req)
	case path == "/api/events" && req.Method == http.MethodGet:
		r.handleGetEvents(w, req)
	case path == "/api/files" && req.Method == http.MethodGet:
		r.handleGetFiles(w, req)
	case strings.HasPrefix(path, "/api/files/") && req.Method == http.MethodGet:
		r.handleGetFile(w, req)
	case path == "/api/stats" && req.Method == http.MethodGet:
		r.handleGetStats(w, req)
	default:
		http.NotFound(w, req)
	}
}

func (r *Router) handlePostEvents(w http.ResponseWriter, req *http.Request) {
	if req.Header.Get("Content-Type") != "application/x-ndjson" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "content-type must be application/x-ndjson",
		})
		return
	}

	start := time.Now()

	// Parse events using streaming parser
	p := parser.NewParser(req.Body)
	events, err := p.ParseEvents()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": fmt.Sprintf("failed to parse events: %v", err),
		})
		return
	}

	if len(events) == 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "no events found in request",
		})
		return
	}

	// Process events through batcher
	if err := r.batcher.ProcessEvents(events); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"error": fmt.Sprintf("failed to process events: %v", err),
		})
		return
	}

	// Record stats
	for range events {
		r.stats.RecordEvent()
	}

	// Store recent events
	r.addRecentEvents(events)

	// Return success
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "ok",
		"count":   len(events),
		"elapsed": time.Since(start).String(),
	})
}

func (r *Router) handleGetEvents(w http.ResponseWriter, req *http.Request) {
	recentEventsMu.RLock()
	events := make([]*models.Event, len(recentEventsList))
	copy(events, recentEventsList)
	recentEventsMu.RUnlock()

	// Limit to last 100 for API
	if len(events) > 100 {
		events = events[len(events)-100:]
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"events": events,
		"count":  len(events),
	})
}

func (r *Router) handleGetFiles(w http.ResponseWriter, req *http.Request) {
	files, err := r.stats.ListFiles()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"files": files,
		"count": len(files),
	})
}

func (r *Router) handleGetFile(w http.ResponseWriter, req *http.Request) {
	filename := strings.TrimPrefix(req.URL.Path, "/api/files/")
	if filename == "" {
		http.NotFound(w, req)
		return
	}

	// Security: prevent directory traversal
	if strings.Contains(filename, "..") || strings.Contains(filename, "/") {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	filepath := filepath.Join(r.config.DataDir, filename)
	
	// Check if file exists
	if _, err := os.Stat(filepath); os.IsNotExist(err) {
		http.NotFound(w, req)
		return
	}

	// Set appropriate content type
	if strings.HasSuffix(filename, ".csv") {
		w.Header().Set("Content-Type", "text/csv")
	} else if strings.HasSuffix(filename, ".json") {
		w.Header().Set("Content-Type", "application/json")
	}

	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	http.ServeFile(w, req, filepath)
}

func (r *Router) handleGetStats(w http.ResponseWriter, req *http.Request) {
	stats := r.stats.GetStats()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func (r *Router) handleHealth(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
		"time":   time.Now().Format(time.RFC3339),
	})
}

func (r *Router) addRecentEvents(events []*models.Event) {
	recentEventsMu.Lock()
	defer recentEventsMu.Unlock()

	recentEventsList = append(recentEventsList, events...)
	
	// Keep only recent events
	if len(recentEventsList) > maxRecentEvents {
		recentEventsList = recentEventsList[len(recentEventsList)-maxRecentEvents:]
	}
}

func (r *Router) serveDashboard(w http.ResponseWriter, req *http.Request) {
	html := getDashboardHTML()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}

func getDashboardHTML() string {
	return `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>EventStream Hub - Dashboard</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            padding: 20px;
        }
        .container {
            max-width: 1400px;
            margin: 0 auto;
        }
        .header {
            background: white;
            padding: 30px;
            border-radius: 10px;
            box-shadow: 0 4px 6px rgba(0,0,0,0.1);
            margin-bottom: 20px;
        }
        .header h1 {
            color: #333;
            margin-bottom: 10px;
        }
        .header p {
            color: #666;
        }
        .stats-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
            gap: 20px;
            margin-bottom: 20px;
        }
        .stat-card {
            background: white;
            padding: 25px;
            border-radius: 10px;
            box-shadow: 0 4px 6px rgba(0,0,0,0.1);
        }
        .stat-card h3 {
            color: #666;
            font-size: 14px;
            text-transform: uppercase;
            margin-bottom: 10px;
        }
        .stat-card .value {
            font-size: 32px;
            font-weight: bold;
            color: #667eea;
        }
        .section {
            background: white;
            padding: 30px;
            border-radius: 10px;
            box-shadow: 0 4px 6px rgba(0,0,0,0.1);
            margin-bottom: 20px;
        }
        .section h2 {
            color: #333;
            margin-bottom: 20px;
            padding-bottom: 10px;
            border-bottom: 2px solid #667eea;
        }
        .events-list {
            max-height: 400px;
            overflow-y: auto;
        }
        .event-item {
            padding: 15px;
            border-bottom: 1px solid #eee;
            font-family: 'Courier New', monospace;
            font-size: 12px;
        }
        .event-item:last-child {
            border-bottom: none;
        }
        .event-time {
            color: #667eea;
            font-weight: bold;
        }
        .files-table {
            width: 100%;
            border-collapse: collapse;
        }
        .files-table th {
            background: #f5f5f5;
            padding: 12px;
            text-align: left;
            font-weight: 600;
            color: #333;
        }
        .files-table td {
            padding: 12px;
            border-bottom: 1px solid #eee;
        }
        .files-table tr:hover {
            background: #f9f9f9;
        }
        .btn {
            display: inline-block;
            padding: 8px 16px;
            background: #667eea;
            color: white;
            text-decoration: none;
            border-radius: 5px;
            font-size: 14px;
            transition: background 0.3s;
        }
        .btn:hover {
            background: #5568d3;
        }
        .refresh-btn {
            float: right;
            margin-top: -40px;
        }
        .loading {
            text-align: center;
            padding: 20px;
            color: #666;
        }
        .empty-state {
            text-align: center;
            padding: 40px;
            color: #999;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>EventStream Hub</h1>
            <p>Real-time event tracking and analytics dashboard</p>
        </div>

        <div class="stats-grid" id="stats-grid">
            <div class="stat-card">
                <h3>Total Events</h3>
                <div class="value" id="total-events">-</div>
            </div>
            <div class="stat-card">
                <h3>Total Files</h3>
                <div class="value" id="total-files">-</div>
            </div>
            <div class="stat-card">
                <h3>Open Files</h3>
                <div class="value" id="open-files">-</div>
            </div>
            <div class="stat-card">
                <h3>Data Size</h3>
                <div class="value" id="data-size">-</div>
            </div>
        </div>

        <div class="section">
            <h2>Recent Events <button class="btn refresh-btn" onclick="loadData()">Refresh</button></h2>
            <div class="events-list" id="events-list">
                <div class="loading">Loading events...</div>
            </div>
        </div>

        <div class="section">
            <h2>Generated Files</h2>
            <div id="files-container">
                <div class="loading">Loading files...</div>
            </div>
        </div>
    </div>

    <script>
        function formatBytes(bytes) {
            if (bytes === 0) return '0 B';
            const k = 1024;
            const sizes = ['B', 'KB', 'MB', 'GB'];
            const i = Math.floor(Math.log(bytes) / Math.log(k));
            return Math.round(bytes / Math.pow(k, i) * 100) / 100 + ' ' + sizes[i];
        }

        function formatTime(timeStr) {
            if (!timeStr) return '-';
            const date = new Date(timeStr);
            return date.toLocaleString();
        }

        async function loadStats() {
            try {
                const response = await fetch('/api/stats');
                const stats = await response.json();
                
                document.getElementById('total-events').textContent = stats.total_events.toLocaleString();
                document.getElementById('total-files').textContent = stats.total_files;
                document.getElementById('open-files').textContent = stats.open_files;
                document.getElementById('data-size').textContent = formatBytes(stats.data_dir_size_bytes);
            } catch (error) {
                console.error('Failed to load stats:', error);
            }
        }

        async function loadEvents() {
            try {
                const response = await fetch('/api/events');
                const data = await response.json();
                const eventsList = document.getElementById('events-list');
                
                if (data.events && data.events.length > 0) {
                    eventsList.innerHTML = data.events.slice().reverse().map(event => `
                        <div class="event-item">
                            <span class="event-time">${formatTime(event.time)}</span> | 
                            UUID: ${event.uuid} | 
                            ID: ${event.id} | 
                            Active: ${event.active} | 
                            Email: ${event.email}
                        </div>
                    `).join('');
                } else {
                    eventsList.innerHTML = '<div class="empty-state">No events yet. Send some events to see them here!</div>';
                }
            } catch (error) {
                console.error('Failed to load events:', error);
                document.getElementById('events-list').innerHTML = '<div class="empty-state">Failed to load events</div>';
            }
        }

        async function loadFiles() {
            try {
                const response = await fetch('/api/files');
                const data = await response.json();
                const container = document.getElementById('files-container');
                
                if (data.files && data.files.length > 0) {
                    container.innerHTML = `
                        <table class="files-table">
                            <thead>
                                <tr>
                                    <th>Filename</th>
                                    <th>Time Range</th>
                                    <th>Events</th>
                                    <th>Size</th>
                                    <th>Modified</th>
                                    <th>Action</th>
                                </tr>
                            </thead>
                            <tbody>
                                ${data.files.map(file => `
                                    <tr>
                                        <td>${file.name}</td>
                                        <td>${file.time_range}</td>
                                        <td>${file.event_count.toLocaleString()}</td>
                                        <td>${formatBytes(file.size)}</td>
                                        <td>${formatTime(file.modified_time)}</td>
                                        <td><a href="/api/files/${file.name}" class="btn" download>Download</a></td>
                                    </tr>
                                `).join('')}
                            </tbody>
                        </table>
                    `;
                } else {
                    container.innerHTML = '<div class="empty-state">No files generated yet. Files will appear here after events are processed.</div>';
                }
            } catch (error) {
                console.error('Failed to load files:', error);
                document.getElementById('files-container').innerHTML = '<div class="empty-state">Failed to load files</div>';
            }
        }

        function loadData() {
            loadStats();
            loadEvents();
            loadFiles();
        }

        // Load data on page load
        loadData();

        // Auto-refresh every 5 seconds
        setInterval(loadData, 5000);
    </script>
</body>
</html>`
}

