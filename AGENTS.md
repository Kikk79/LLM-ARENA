# LLM Arena - Agent Guide

This document helps future agents understand and work effectively in this codebase.

## Project Overview

**LLM Arena** is a web application where two Large Language Models debate each other on a shared topic. The application uses a dual-stack architecture with Go backend and Angular frontend, supporting both local (LM Studio) and cloud (OpenRouter) LLM providers.

- **Backend**: Go (REST API + Server-Sent Events for streaming)
- **Frontend**: Angular (TypeScript, standalone components)
- **Key Feature**: Real-time streaming debate between two LLMs with full conversation history

## Commands

### Backend (Go)
Located in `backend/` directory:

```bash
cd backend
go mod tidy              # Initialize dependencies
go run main.go          # Start development server
```

Server runs on `http://localhost:3000` (not 8080 as in some docs).

### Frontend (Angular)
Located in `frontend/` directory:

```bash
cd frontend
npm install             # Install dependencies (one-time)
npm start               # Start development server
```

Access at `http://localhost:4200`.

### Quick Start
Use the provided startup scripts in the root directory:
- **Windows**: `start-arena.bat` (double-click)
- **PowerShell**: `start-arena.ps1` (Run with PowerShell)

These automatically launch both backend and frontend in separate terminal windows.

## Architecture

### Backend Structure (`backend/`)
```
main.go                 # HTTP server with endpoints
pkg/
  llm/
    client.go           # Generic OpenAI-compatible client
  arena/
    arena.go            # Debate orchestration logic
  security/
    middleware.go       # CORS middleware (note: not implemented, CORS in main.go)
```

**Key Endpoints:**
- `POST /api/config/{id}` - Store debate configuration
- `GET /api/stream/{id}` - SSE stream for debate
- `GET /api/models` - Fetch available models from provider

**Core Components:**
- `LLMClient`: Generic client handling OpenAI-compatible APIs (LM Studio & OpenRouter)
- `Arena`: Manages turn-taking logic and conversation history
- `SSEServer`: Handles Server-Sent Events streaming

### Frontend Structure (`frontend/src/app/`)
```
app.component.ts        # Main component wrapper
app.config.ts           # Application configuration
debate.service.ts       # HTTP/SSE communication
models.ts               # TypeScript interfaces
setup.component.ts      # Configuration form
arena.component.ts      # Debate display component
```

## Code Patterns & Conventions

### Backend (Go)

**Error Handling:**
- Explicit error checking after operations
- HTTP errors return proper status codes
- Stream errors sent via SSE events

**Streaming Pattern:**
```go
stream, errChan := client.ChatStream(messages, maxTokens)
// Use select for concurrent stream/error handling
```

**Memory Management:**
- Background cleanup routine runs every 5 minutes
- Config entries auto-expire after 10 minutes
- Session-based storage (not persistent)

**API Request Pattern:**
- BaseURL should end with `/v1` (e.g., `http://localhost:1234/v1`)
- Automatic path completion for `/chat/completions` and `/models`
- OpenRouter-specific headers included (optional but present)

### Frontend (Angular)

**Component Pattern:** Standalone components (no NgModules)
```typescript
@Component({
  selector: 'app-component',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './component.html',
  styleUrl: './component.scss'
})
```

**Styling:** SCSS with component-specific styles

**Type Definitions:** Centralized in `models.ts`

## Testing

**Current State:** Test infrastructure exists but is NOT wired up.

- **Backend**: No test files or commands found
- **Frontend**: 
  - `package.json` shows test script: `ng test`
  - Configured to use `@angular/build:unit-test` (but may not be functional)
  - `test.ts` spec file exists but uses Vitest comments (inconsistency)

**Note**: Do not assume tests work. Run manual verification after changes.

## Configuration Files

### Backend
- `go.mod` - Go module definition (Go 1.21)
- No external config files (hardcoded defaults in code)

### Frontend
- `angular.json` - Angular CLI configuration
- `package.json` - Dependencies and scripts
- `tsconfig.json` - TypeScript configuration
- `.editorconfig` - Editor formatting rules

### Development Tools
- **Prettier** configured in `frontend/package.json` (printWidth: 100, singleQuote: true)

## Important Gotchas

### CORS Configuration
CORS is configured in `main.go:39`:
```go
security.CORSMiddleware("http://localhost:4200", mux)
```

Frontend must run on `localhost:4200` for development. Adjust for production.

### Port Numbers
- **Backend**: Port 3000 (not 8080 as some READMEs suggest)
- **Frontend**: Port 4200
- **LM Studio**: Default is 1234 (but configurable)

### Streaming Limitations
- `WriteTimeout` must be 0 for SSE to work (infinite)
- Response flusher required for SSE
- Connection must stay alive during entire debate

### API Compatibility
- Designed for OpenAI-compatible APIs (both LM Studio and OpenRouter)
- Automatic special token filtering (e.g., `<s>`, `</s>`, `<|endoftext|>`)
- Supports reasoning models (e.g., Gemini 3 Pro) but ignores reasoning field

### Memory Safety
- Server-side config store uses sync.RWMutex for thread safety
- Automatic cleanup prevents memory leaks
- No persistent storage (in-memory only)

## Project-Specific Context

### Debate Flow
1. User configures both LLMs (A and B) with separate API settings
2. System alternates turns between participants
3. Full conversation history maintained with role attribution
4. Each participant sees own messages as 'assistant', opponent as 'user'
5. Optional sentence limits per response (configurable)

### Message Structure
- `turn_start` - Beginning of a participant's turn
- `chunk` - Streaming response chunk
- `turn_end` - End of turn with complete message
- `error` - Error event
- `done` - Debate completion

### Special Features
- **Model Detection**: Frontend can query `/api/models` to fetch available models
- **Sentence Limiting**: Backend enforces sentence limits with estimated token counts
- **Debug Logging**: Verbose logging for LLM interactions and debate flow
- **Delay**: 2-second pause between turns for readability

## Dependencies

### Backend
- No external dependencies (standard library only)

### Frontend
- Angular 21.x
- UUID for ID generation
- RxJS for reactive programming
- Vitest (potentially for testing, not currently used)

## Environment Notes
- **Platform**: Windows (startup scripts are Windows-specific)
- **Git**: Repository uses .gitignore with `.claude/.chats/` exclusion for privacy
- **Security**: API keys sent in request bodies, not logged