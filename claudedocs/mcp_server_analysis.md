# MCP Server Configuration Analysis

## Current MCP Server Configuration

Based on `.claude.json` analysis:

### 1. Global MCP Servers (10 servers)

| Server Name | Type | Transport | Status |
|-------------|------|-----------|--------|
| sequential-thinking | stdio | npx @modelcontextprotocol/server-sequential-thinking | Active |
| context7 | stdio | npx @upstash/context7-mcp | Active |
| playwright | stdio | npx @playwright/mcp | Active |
| serena | stdio | uvx serena | Active |
| chrome-devtools | stdio | npx chrome-devtools-mcp | Active |
| magic | stdio | npx @21st-dev/magic | Active |
| tavily | stdio | npx mcp-remote (Tavily API) | Active |
| filesystem-with-morph | stdio | npx @morph-llm/morph-fast-apply | Active |
| sequentialthinking | http | http://127.0.0.1:11225/mcp | Active |
| MCP_DOCKER | unknown | docker mcp gateway run | Inactive |

### 2. Issues Identified

#### Issue 2.1: Duplicate Sequential Thinking Servers
**Problem**: Two servers for the same functionality:
- `sequential-thinking` (stdio via npx)
- `sequentialthinking` (http via localhost:11225)

**Analysis**:
- These represent the SAME MCP server with different transports
- stdio transport: Spawns server as subprocess
- http transport: Connects to already-running server

**Impact**:
- Tool duplication in Claude's available tools
- Confusion about which transport is actually used
- Potential for conflicts if both are enabled

**Recommendation**:
- Keep **ONLY ONE** transport
- stdio is recommended (easier to manage, automatic lifecycle)
- Remove the http version unless you specifically run a persistent server

#### Issue 2.2: MCP_DOCKER Missing Type Field
**Problem**: MCP_DOCKER server has no `type` field

**Current Config**:
```json
"MCP_DOCKER": {
  "command": "docker",
  "args": ["mcp", "gateway", "run"],
  "env": { ... }
}
```

**Impact**: Claude Code may not know how to connect to this server

**Recommendation**: Add `"type": "stdio"` field

#### Issue 2.3: Project-Level Disabled Servers
**Problem**: LLM-ARENA project has 3 disabled MCP servers:
- sequentialthinking (http version)
- serena
- MCP_DOCKER

**Analysis**:
- This is intentional configuration per-project
- Disabling sequentialthinking (http) is good if using stdio version
- Disabling serena might impact semantic code operations
- Disabling MCP_DOCKER is fine if not using Docker-based MCPs

**Recommendation**: Document WHY these are disabled for this project

### 3. Recommended Actions

#### Option A: Minimal Fix (Keep Both Transports)
If you want to keep both stdio and http versions of sequential-thinking:

1. Rename servers for clarity:
   - `sequential-thinking-stdio` (current stdio version)
   - `sequential-thinking-http` (current http version)

2. Document when to use each:
   - stdio: Default, automatic server lifecycle
   - http: When running persistent server separately

3. Fix MCP_DOCKER type:
   ```json
   "MCP_DOCKER": {
     "type": "stdio",
     "command": "docker",
     ...
   }
   ```

#### Option B: Recommended Fix (Remove Duplicate)
Simplify configuration by removing duplicate:

1. Remove `sequentialthinking` (http version) from global config
2. Keep `sequential-thinking` (stdio version) only
3. Fix MCP_DOCKER type field
4. Document disabled servers in project

### 4. MCP Server Health Status

✅ **Working Servers** (tested):
- sequential-thinking (stdio) - Responds correctly
- context7 (stdio) - Responds correctly
- playwright (stdio) - Responds correctly

❓ **Untested Servers**:
- serena - Requires uvx and GitHub repo
- chrome-devtools - Not tested yet
- magic - Requires API key (configured)
- tavily - Requires API key (configured)
- filesystem-with-morph - Requires API key (configured)
- sequentialthinking (http) - Requires separate server process
- MCP_DOCKER - Requires Docker and gateway setup

### 5. Security Considerations

**API Keys Exposed in Config**:
- magic: API key visible in .claude.json
- tavily: API key in URL
- filesystem-with-morph: API key in env

**Recommendation**:
- Keys are in user home directory (.claude.json) - acceptable for personal use
- For team environments: Use environment variables instead
- Consider using key rotation for exposed keys

### 6. Configuration Health Score

**MCP Configuration Score**: 70/100

**Breakdown**:
- Server Definitions: 80/100 (1 missing type field)
- Server Diversity: 90/100 (good variety of tools)
- Configuration Clarity: 60/100 (duplicate servers, unclear naming)
- Documentation: 50/100 (no inline documentation)
- Security: 70/100 (API keys in config but home directory)

### 7. Next Steps

1. Decide on sequential-thinking transport (stdio vs http)
2. Fix MCP_DOCKER type field
3. Add documentation for disabled servers
4. Test untested MCP servers
5. Consider environment variables for API keys

## Summary

The MCP server configuration is **functional but needs cleanup**. The primary issue is the duplicate sequential-thinking server. All other issues are minor and don't affect functionality.
