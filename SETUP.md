# Setup Guide

This guide will help you install all required dependencies for EventStream Hub.

## Required Software

### 1. Go (Golang) - Version 1.24 or later

#### Windows Installation:

**Option A: Using Chocolatey (Recommended)**
```powershell
# Install Chocolatey if you don't have it
# Run PowerShell as Administrator, then:
Set-ExecutionPolicy Bypass -Scope Process -Force; [System.Net.ServicePointManager]::SecurityProtocol = [System.Net.ServicePointManager]::SecurityProtocol -bor 3072; iex ((New-Object System.Net.WebClient).DownloadString('https://community.chocolatey.org/install.ps1'))

# Install Go
choco install golang
```

**Option B: Manual Installation**
1. Download Go from: https://go.dev/dl/
2. Download the Windows installer (`.msi` file)
3. Run the installer and follow the prompts
4. Restart your terminal/PowerShell

**Option C: Using winget**
```powershell
winget install GoLang.Go
```

**Verify Installation:**
```powershell
go version
```

### 2. Docker Desktop (for Windows)

**Option A: Using Chocolatey**
```powershell
choco install docker-desktop
```

**Option B: Using winget**
```powershell
winget install Docker.DockerDesktop
```

**Option C: Manual Installation**
1. Download Docker Desktop from: https://www.docker.com/products/docker-desktop/
2. Run the installer
3. Restart your computer when prompted
4. Start Docker Desktop from the Start menu

**Verify Installation:**
```powershell
docker --version
docker-compose --version
```

## Project Setup

Once Go and Docker are installed:

### 1. Install Go Dependencies

```powershell
cd path\to\eventstream-hub
go mod download
```

**Note:** Replace `path\to\eventstream-hub` with your actual project directory path.

### 2. Verify Setup

**Option A: Build the project**
```powershell
go build -o eventstream-hub.exe ./cmd/server
```

**Option B: Run with Docker (Recommended)**
```powershell
docker-compose up
```

## Quick Start After Installation

### Using Docker (Easiest):
```powershell
docker-compose up
```
Then open: http://localhost:8080

### Using Go directly:
```powershell
go build -o eventstream-hub.exe ./cmd/server
.\eventstream-hub.exe
```
Then open: http://localhost:8080

## Troubleshooting

### Go not found
- Make sure Go is added to your PATH
- Restart your terminal after installation
- Check: `$env:PATH` should contain Go's bin directory (usually `C:\Program Files\Go\bin`)

### Docker not found
- Make sure Docker Desktop is running
- Restart your terminal after installation
- Docker Desktop must be started before using docker commands

### Port 8080 already in use
- Change the port in `docker-compose.yml` or set `PORT` environment variable
- Example: `$env:PORT=3000; .\eventstream-hub.exe`

## Next Steps

After installation, see the [README.md](README.md) for usage instructions and API documentation.

