@echo off
SETLOCAL
echo ==========================================
echo       LLM-ARENA STARTUP SCRIPT
echo ==========================================

REM Get the absolute path of the current directory
SET "ROOT_DIR=%~dp0"

REM Check if Backend directory exists
IF NOT EXIST "%ROOT_DIR%backend" (
    echo [ERROR] Backend directory not found at: %ROOT_DIR%backend
    PAUSE
    EXIT /B 1
)

REM Check if Frontend directory exists
IF NOT EXIST "%ROOT_DIR%frontend" (
    echo [ERROR] Frontend directory not found at: %ROOT_DIR%frontend
    PAUSE
    EXIT /B 1
)

echo.
echo [1/2] Launching Go Backend...
start "LLM-ARENA Backend" cmd /k "cd /d "%ROOT_DIR%backend" && echo Starting Go Server... && go run main.go"

echo.
echo [2/2] Checking Frontend Dependencies...
cd /d "%ROOT_DIR%frontend"
IF NOT EXIST "node_modules" (
    echo [INFO] node_modules not found. Installing dependencies...
    call npm install
    IF %ERRORLEVEL% NEQ 0 (
        echo [ERROR] npm install failed. Please check your nodejs installation.
        PAUSE
        EXIT /B 1
    )
)

echo.
echo [3/3] Launching Angular Frontend...
echo       (This may take a moment to compile)
REM Using npm start to ensure local ng binary is used
start "LLM-ARENA Frontend" cmd /k "cd /d "%ROOT_DIR%frontend" && echo Starting Angular Dev Server... && npm start"

echo.
echo ==========================================
echo    All systems launched.
echo    Backend: http://localhost:8080
echo    Frontend: http://localhost:4200
echo ==========================================
timeout /t 5
