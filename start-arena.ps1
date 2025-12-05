$ErrorActionPreference = "Stop"
$scriptPath = $PSScriptRoot

Write-Host "==========================================" -ForegroundColor Cyan
Write-Host "       LLM-ARENA STARTUP SCRIPT" -ForegroundColor Cyan
Write-Host "==========================================" -ForegroundColor Cyan
Write-Host ""

# Backend Configuration
$backendPath = Join-Path $scriptPath "backend"
if (Test-Path $backendPath) {
    Write-Host "[1/3] Launching Go Backend..." -ForegroundColor Green
    Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd '$backendPath'; Write-Host 'Starting Go Backend...' -ForegroundColor Green; go run main.go"
} else {
    Write-Error "Backend directory not found at $backendPath"
    exit 1
}

# Frontend Configuration
$frontendPath = Join-Path $scriptPath "frontend"
if (Test-Path $frontendPath) {
    Write-Host "[2/3] Checking Frontend Dependencies..." -ForegroundColor Yellow
    
    # Check for node_modules
    $nodeModulesPath = Join-Path $frontendPath "node_modules"
    if (-not (Test-Path $nodeModulesPath)) {
        Write-Host "Node modules not found. Installing dependencies (this happens once)..." -ForegroundColor Yellow
        Push-Location $frontendPath
        try {
            npm install
        } catch {
            Write-Error "Failed to run 'npm install'. Is Node.js installed?"
            Pop-Location
            exit 1
        }
        Pop-Location
    }

    Write-Host "[3/3] Launching Angular Frontend..." -ForegroundColor Green
    # Small delay to ensure backend window initiates first
    Start-Sleep -Seconds 2
    
    # FORCE use of npm start which uses local node_modules binaries
    # We avoid 'ng serve' directly to prevent global path issues
    Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd '$frontendPath'; Write-Host 'Starting Angular Frontend via npm...' -ForegroundColor Green; npm start"
} else {
    Write-Error "Frontend directory not found at $frontendPath"
    exit 1
}

Write-Host ""
Write-Host "All systems launched." -ForegroundColor Cyan
Write-Host "Backend API: http://localhost:8080" -ForegroundColor Gray
Write-Host "Frontend UI: http://localhost:4200" -ForegroundColor Gray
