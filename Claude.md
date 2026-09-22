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


# PROJECT_PLAN Integration
# Added by Claude Config Manager Extension

When working on this project, always refer to and maintain the project plan located at `PROJECT_PLAN.md` in the workspace root.

**Instructions for Claude Code:**
1. **Read the project plan first** - Always check `PROJECT_PLAN.md` when starting work to understand the project context, architecture, and current priorities.
2. **Update the project plan regularly** - When making significant changes, discoveries, or completing major features, update the relevant sections in PROJECT_PLAN.md to keep it current.
3. **Use it for context** - Reference the project plan when making architectural decisions, understanding dependencies, or explaining code to ensure consistency with project goals.

**Plan Mode Integration:**
- **When entering plan mode**: Read the current PROJECT_PLAN.md to understand existing context and priorities
- **During plan mode**: Build upon and refine the existing project plan structure
- **When exiting plan mode**: ALWAYS update PROJECT_PLAN.md with your new plan details, replacing or enhancing the relevant sections (Architecture, TODO, Development Workflow, etc.)
- **Plan persistence**: The PROJECT_PLAN.md serves as the permanent repository for all planning work - plan mode should treat it as the single source of truth

This ensures better code quality and maintains project knowledge continuity across different Claude Code sessions and plan mode iterations.

# MCP Server and Plugin Configuration
# Added: 2025-12-16

## Critical Fixes Applied

### 1. npm/npx Installation Fix
**Status**: ✅ FIXED (2025-12-16)
- Fixed corrupted npm installation via Volta
- All npx-based MCP servers now functional
- npm: 11.6.2, npx: 11.6.2

### 2. Hookify Plugin Import Error Fix
**Status**: ✅ FIXED (2025-12-16)
- Fixed Python import paths in all hookify hook scripts
- Changed from `from hookify.core.*` to `from core.*`
- All hook events now working: PreToolUse, PostToolUse, Stop, UserPromptSubmit

### 3. Ralph-Wiggum Plugin
**Status**: ⚠️ DISABLED (Windows incompatible)
- Plugin uses Bash scripts not supported on native Windows
- Recommended: Keep disabled or use WSL

## Active MCP Servers
All servers configured in `C:\Users\klaus\.claude.json`:
- sequential-thinking (stdio) - ✅ Working
- context7 (stdio) - ✅ Working
- playwright (stdio) - ✅ Working
- serena (stdio) - ✅ Working
- chrome-devtools (stdio) - ✅ Working
- magic (stdio) - ✅ Working
- tavily (stdio) - ✅ Working
- filesystem-with-morph (stdio) - ✅ Working

## Enabled Plugins
13 plugins enabled in `C:\Users\klaus\.claude\settings.json`:
- hookify - ✅ Fixed and working
- code-review, commit-commands, feature-dev
- pr-review-toolkit, frontend-design
- document-skills, example-skills
- algorithmic-art, agent-sdk-dev
- explanatory-output-style, learning-output-style
- security-guidance

## Documentation
For detailed information, see:
- `MCP_DIAGNOSTIC_REPORT.md` - MCP server analysis
- `HOOKIFY_FIX_REPORT.md` - Hookify fix details
- `COMPLETE_FIX_SUMMARY.md` - Overall summary
