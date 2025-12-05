Claude.MD

# LLM Debate Arena - Master Plan

## 1. Project Goal

Create a web application where two Large Language Models (LLMs) debate each other based on a shared topic.

- **Stack**: Golang (Backend), Angular (Frontend).
- **Providers**: Support for LM Studio (Local) and OpenRouter (Cloud).
- **Configuration**: Separate settings (Model, URL, Key, System Prompt) for each debater.

## 2. Architecture

### Backend (Go)

- **Type**: REST API + Server-Sent Events (SSE) for real-time stream.
- **Core Components**:
  - `LLMClient`: A generic client handling OpenAI-compatible API requests (handling both LM Studio and OpenRouter via Base URL switching).
  - `Arena`: The orchestrator that manages the turn-taking logic.
  - `History`: Keeps track of the conversation context.
- **Endpoints**:
  - `POST /api/debate/start`: Accepts config for Debater A, Debater B, and Topic. Starts the SSE stream.
  - `GET /api/debate/stream`: The SSE endpoint pushing message chunks to the frontend.

### Frontend (Angular)

- **Components**:
  - `SetupComponent`: Form for configuring both LLMs (API Key, Base URL, Model Name, System Prompt) and the Topic.
  - `ArenaComponent`: Displays the chat interface.
  - `MessageBubbleComponent`: Renders individual messages (Markdown support).
- **Services**:
  - `ArenaService`: Manages the HTTP connection and SSE stream handling.

## 3. Data Flow

1. User configures Debater A (e.g., "Socrates", LM Studio) and Debater B (e.g., "Nietzsche", OpenRouter).
2. User sets Topic (e.g., "Is free will an illusion?").
3. Frontend sends payload to Backend.
4. Backend initializes the debate.
5. **Loop**:
   - Backend constructs prompt for Debater A (System Prompt A + Conversation History).
   - Backend calls Provider A.
   - Backend streams Provider A's response to Frontend via SSE.
   - Backend saves response to History.
   - Backend constructs prompt for Debater B (System Prompt B + Conversation History).
   - Backend calls Provider B.
   - Backend streams Provider B's response to Frontend via SSE.
   - Repeat.

## 4. Constraints

- NO Placeholder code.
- NO Skeleton buttons.
- Full Error handling (e.g., if LM Studio is offline).
