# LLM Arena - Installation & Run Guide

## Prerequisites
- Go 1.21+
- Node.js 18+
- Angular CLI (`npm install -g @angular/cli`)

## Setup Instructions

### 1. Backend (Golang)
The backend manages the debate logic and streams responses.

```bash
cd backend
go mod tidy
go run main.go
```
Server will start on `http://localhost:8080`.

### 2. Frontend (Angular)
If the automatic setup failed to create the project structure:

1.  Open a terminal in `frontend` folder.
2.  Run `npm install` to ensure dependencies are ready.
3.  If you see errors about missing `angular.json`, run:
    ```bash
    cd ..
    ng new frontend --directory=frontend --style=scss --routing=false --skip-git
    ```
    (Select "No" for routing if asked).
4.  Install the UUID library:
    ```bash
    npm install uuid @types/uuid
    ```
5.  Start the app:
    ```bash
    ng serve
    ```
    Access at `http://localhost:4200`.

## Usage
1. Open `http://localhost:4200`.
2. **Left Side**: Configure Debater A (e.g., LM Studio).
   - URL: `http://localhost:1234/v1`
   - Model: `local-model` (or whatever you loaded)
3. **Right Side**: Configure Debater B (e.g., OpenRouter).
   - URL: `https://openrouter.ai/api/v1`
   - Key: Your OpenRouter API Key
4. **Center**: Enter Topic.
5. Click **Start Debate**.

## Troubleshooting
- **CORS Errors**: The backend is configured to allow all origins (`*`). If you see CORS errors, check the browser console.
- **Connection Refused**: Ensure LM Studio is running and the server is started.

## ⚡ Quick Start (One-Click)

Instead of running terminals manually, you can use the provided startup scripts in the root directory:

*   **Windows Batch**: Double-click `start-arena.bat`
*   **PowerShell**: Right-click `start-arena.ps1` and select "Run with PowerShell"

These scripts will automatically open two terminal windows for the backend and frontend.