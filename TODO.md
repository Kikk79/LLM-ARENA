# Project TODOs

## Phase 1: Environment & Setup
- [x] Create Project Directory Structure (`backend`, `frontend`)
- [x] Initialize Go Module (`go mod init llm-arena`)
- [x] Initialize Angular App (`ng new frontend`) - *Attempted, Manual Fix might be needed*

## Phase 2: Backend Development (Golang)
- [x] Create `pkg/llm`: Generic OpenAI-compatible HTTP Client.
- [x] Create `pkg/arena`: Logic for managing the debate loop.
- [x] Create `main.go`: HTTP Server setup with CORS and SSE headers.
- [x] Implement `/api/stream` endpoint.

## Phase 3: Frontend Development (Angular)
- [x] Generate `DebateService` (SSE handling).
- [x] Create `SetupComponent` (Forms).
- [x] Create `ChatComponent` (Visuals - ArenaComponent).
- [x] Implement `app.config.ts` and `app.component.ts`.

## Phase 4: Integration & Testing
- [x] Integration hooks ready.
- [x] User to run `npm install` and `go run main.go`.

- [x] Create startup automation scripts (`start-arena.bat` and `start-arena.ps1`)