# Examples

This directory contains example scripts for sending events to EventStream Hub.

## Usage

### Bash/Shell (Linux/Mac)

```bash
chmod +x example-request.sh
./example-request.sh
```

### PowerShell (Windows)

```powershell
.\example-request.ps1
```

## Event Format

Events should be sent as newline-delimited JSON (NDJSON) with the following structure:

```json
{
  "time": "2024-01-01T12:00:00Z",
  "uuid": "550e8400-e29b-41d4-a716-446655440000",
  "id": 12345,
  "active": true,
  "email": "user@example.com",
  "phone": "123-456-7890",
  "description": "Event description",
  "credits": 100.5
}
```

## Integration Examples

### JavaScript/Node.js

```javascript
const events = [
  {
    time: new Date().toISOString(),
    uuid: crypto.randomUUID(),
    id: 1,
    active: true,
    email: "user@example.com",
    phone: "123-456-7890",
    description: "User action",
    credits: 100.0
  }
];

const response = await fetch('http://localhost:8080/api/events', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/x-ndjson'
  },
  body: events.map(e => JSON.stringify(e)).join('\n')
});
```

### Python

```python
import requests
import json
from datetime import datetime

events = [
    {
        "time": datetime.utcnow().isoformat() + "Z",
        "uuid": "550e8400-e29b-41d4-a716-446655440000",
        "id": 1,
        "active": True,
        "email": "user@example.com",
        "phone": "123-456-7890",
        "description": "User action",
        "credits": 100.0
    }
]

ndjson = "\n".join(json.dumps(event) for event in events)

response = requests.post(
    "http://localhost:8080/api/events",
    headers={"Content-Type": "application/x-ndjson"},
    data=ndjson
)
```

### Go

```go
package main

import (
    "bytes"
    "net/http"
    "time"
)

func sendEvent() error {
    event := `{"time":"` + time.Now().UTC().Format(time.RFC3339) + `","uuid":"550e8400-e29b-41d4-a716-446655440000","id":1,"active":true,"email":"user@example.com","phone":"123-456-7890","description":"Event","credits":100.0}`

    req, err := http.NewRequest("POST", "http://localhost:8080/api/events", bytes.NewBufferString(event))
    if err != nil {
        return err
    }

    req.Header.Set("Content-Type", "application/x-ndjson")
    
    client := &http.Client{Timeout: 10 * time.Second}
    _, err = client.Do(req)
    return err
}
```

