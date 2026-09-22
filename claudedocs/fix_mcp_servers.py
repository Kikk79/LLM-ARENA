#!/usr/bin/env python
"""Fix MCP server configuration issues."""
import json
import shutil
from pathlib import Path
from datetime import datetime

def fix_mcp_servers():
    """Fix MCP server configuration issues."""
    config_path = Path.home() / '.claude.json'
    backup_path = Path.home() / f'.claude.json.backup_mcp.{datetime.now().strftime("%Y%m%d_%H%M%S")}'

    # Create backup
    print(f'Creating backup: {backup_path}')
    shutil.copy(config_path, backup_path)

    # Load config
    with open(config_path, 'r', encoding='utf-8') as f:
        data = json.load(f)

    mcp_servers = data.get('mcpServers', {})
    changes_made = []

    # Fix 1: Add type field to MCP_DOCKER
    if 'MCP_DOCKER' in mcp_servers:
        if 'type' not in mcp_servers['MCP_DOCKER']:
            mcp_servers['MCP_DOCKER']['type'] = 'stdio'
            changes_made.append('Added type field to MCP_DOCKER')
            print('[FIX] Added "type": "stdio" to MCP_DOCKER')

    # Fix 2: Remove duplicate sequentialthinking (http version)
    # Keep only sequential-thinking (stdio version)
    if 'sequentialthinking' in mcp_servers and 'sequential-thinking' in mcp_servers:
        # Remove the http version
        del mcp_servers['sequentialthinking']
        changes_made.append('Removed duplicate sequentialthinking (http) server')
        print('[FIX] Removed duplicate sequentialthinking (http version)')
        print('      Kept sequential-thinking (stdio version)')

        # Also remove from project-level disabled servers
        projects = data.get('projects', {})
        for project_path, project_config in projects.items():
            disabled = project_config.get('disabledMcpServers', [])
            if 'sequentialthinking' in disabled:
                disabled.remove('sequentialthinking')
                print(f'[FIX] Removed sequentialthinking from {project_path} disabled list')
                changes_made.append(f'Cleaned up disabled servers for {project_path}')

    if changes_made:
        # Save updated config
        with open(config_path, 'w', encoding='utf-8') as f:
            json.dump(data, f, indent=2)

        print(f'\n[SUCCESS] MCP server configuration fixed')
        print(f'[SUCCESS] Changes made: {len(changes_made)}')
        for change in changes_made:
            print(f'  - {change}')
        print(f'[SUCCESS] Backup saved to: {backup_path}')
    else:
        print('[INFO] No changes needed')

    return True

if __name__ == '__main__':
    success = fix_mcp_servers()
    exit(0 if success else 1)
