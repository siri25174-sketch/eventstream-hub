# EventStream Hub Installation Script
# This script checks for and installs required dependencies

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "EventStream Hub - Setup Script" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

# Check for Go
Write-Host "Checking for Go..." -ForegroundColor Yellow
try {
    $goVersion = go version 2>&1
    Write-Host "✓ Go is installed: $goVersion" -ForegroundColor Green
} catch {
    Write-Host "✗ Go is not installed" -ForegroundColor Red
    Write-Host ""
    Write-Host "To install Go:" -ForegroundColor Yellow
    Write-Host "  1. Using winget: winget install GoLang.Go" -ForegroundColor White
    Write-Host "  2. Using Chocolatey: choco install golang" -ForegroundColor White
    Write-Host "  3. Manual: Download from https://go.dev/dl/" -ForegroundColor White
    Write-Host ""
}

# Check for Docker
Write-Host "Checking for Docker..." -ForegroundColor Yellow
try {
    $dockerVersion = docker --version 2>&1
    Write-Host "✓ Docker is installed: $dockerVersion" -ForegroundColor Green
} catch {
    Write-Host "✗ Docker is not installed" -ForegroundColor Red
    Write-Host ""
    Write-Host "To install Docker Desktop:" -ForegroundColor Yellow
    Write-Host "  1. Using winget: winget install Docker.DockerDesktop" -ForegroundColor White
    Write-Host "  2. Using Chocolatey: choco install docker-desktop" -ForegroundColor White
    Write-Host "  3. Manual: Download from https://www.docker.com/products/docker-desktop/" -ForegroundColor White
    Write-Host ""
}

# Check for Docker Compose
Write-Host "Checking for Docker Compose..." -ForegroundColor Yellow
try {
    $composeVersion = docker-compose --version 2>&1
    Write-Host "✓ Docker Compose is installed: $composeVersion" -ForegroundColor Green
} catch {
    Write-Host "✗ Docker Compose is not installed" -ForegroundColor Red
    Write-Host "  (Usually included with Docker Desktop)" -ForegroundColor Gray
    Write-Host ""
}

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Next Steps:" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

# Check if we're in the right directory
if (Test-Path "go.mod") {
    Write-Host "✓ Found go.mod - Installing Go dependencies..." -ForegroundColor Yellow
    try {
        go mod download
        Write-Host "✓ Go dependencies installed successfully" -ForegroundColor Green
    } catch {
        Write-Host "✗ Failed to install Go dependencies. Make sure Go is installed." -ForegroundColor Red
    }
} else {
    Write-Host "✗ go.mod not found. Make sure you're in the project root directory." -ForegroundColor Red
}

Write-Host ""
Write-Host "To run the project:" -ForegroundColor Cyan
Write-Host "  Docker: docker-compose up" -ForegroundColor White
Write-Host "  Go:     go build -o eventstream-hub.exe ./cmd/server" -ForegroundColor White
Write-Host ""

