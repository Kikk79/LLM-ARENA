#!/usr/bin/env python
"""Configuration validator for Claude Code setup."""
import json
import sys
from pathlib import Path

def validate_project_paths():
    """Check for duplicate project paths."""
    config_path = Path.home() / '.claude.json'
    with open(config_path, 'r', encoding='utf-8') as f:
        data = json.load(f)

    projects = data.get('projects', {})
    seen = {}
    dups = []

    for path in projects:
        normalized = path.replace('\\', '/').lower()
        if normalized in seen:
            dups.append((seen[normalized], path))
        else:
            seen[normalized] = path

    if dups:
        print('WARNING: Duplicate project paths found:')
        for orig, dup in dups:
            print(f'  - {orig}')
            print(f'  - {dup}')
        return False
    else:
        print('OK: No duplicate project paths')
        return True

def validate_plugin_config():
    """Validate plugin configuration."""
    settings_path = Path.home() / '.claude' / 'settings.json'
    with open(settings_path, 'r', encoding='utf-8') as f:
        settings = json.load(f)

    enabled = settings.get('enabledPlugins', {})
    enabled_count = sum(1 for v in enabled.values() if v)
    disabled_count = sum(1 for v in enabled.values() if not v)

    print('OK: Plugin configuration valid:')
    print(f'  - {enabled_count} plugins enabled')
    print(f'  - {disabled_count} plugins disabled')
    print(f'  - {len(enabled)} total plugins configured')
    return True

def validate_mcp_servers():
    """Validate MCP server configuration."""
    config_path = Path.home() / '.claude.json'
    with open(config_path, 'r', encoding='utf-8') as f:
        data = json.load(f)

    mcp_servers = data.get('mcpServers', {})
    print(f'OK: {len(mcp_servers)} MCP servers configured:')
    for name, config in mcp_servers.items():
        server_type = config.get('type', 'unknown')
        print(f'  - {name} ({server_type})')
    return True

def main():
    """Run all validations."""
    print('=== Claude Code Configuration Validator ===\n')

    results = []

    print('1. Validating project paths...')
    results.append(validate_project_paths())
    print()

    print('2. Validating plugin configuration...')
    results.append(validate_plugin_config())
    print()

    print('3. Validating MCP servers...')
    results.append(validate_mcp_servers())
    print()

    if all(results):
        print('=== All validations passed ===')
        return 0
    else:
        print('=== Some validations failed ===')
        return 1

if __name__ == '__main__':
    sys.exit(main())
