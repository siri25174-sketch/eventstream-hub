# PowerShell example script to send events to EventStream Hub

# Send a single event
$body = @'
{"time":"2024-01-01T12:00:00Z","uuid":"550e8400-e29b-41d4-a716-446655440000","id":12345,"active":true,"email":"user@example.com","phone":"123-456-7890","description":"User logged in","credits":100.5}
'@

Invoke-RestMethod -Uri "http://localhost:8080/api/events" `
    -Method Post `
    -ContentType "application/x-ndjson" `
    -Body $body

# Send multiple events (newline-delimited JSON)
$multiBody = @'
{"time":"2024-01-01T12:00:00Z","uuid":"550e8400-e29b-41d4-a716-446655440000","id":1,"active":true,"email":"user1@example.com","phone":"123-456-7890","description":"Event 1","credits":100.0}
{"time":"2024-01-01T12:00:01Z","uuid":"550e8400-e29b-41d4-a716-446655440001","id":2,"active":false,"email":"user2@example.com","phone":"987-654-3210","description":"Event 2","credits":50.0}
{"time":"2024-01-01T12:00:02Z","uuid":"550e8400-e29b-41d4-a716-446655440002","id":3,"active":true,"email":"user3@example.com","phone":"555-123-4567","description":"Event 3","credits":75.5}
'@

Invoke-RestMethod -Uri "http://localhost:8080/api/events" `
    -Method Post `
    -ContentType "application/x-ndjson" `
    -Body $multiBody

Write-Host "Events sent! Check the dashboard at http://localhost:8080"

