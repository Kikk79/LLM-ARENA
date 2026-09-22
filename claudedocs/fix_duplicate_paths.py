#!/usr/bin/env python
"""Fix duplicate project path entries in .claude.json."""
import json
import shutil
from pathlib import Path
from datetime import datetime

def fix_duplicate_paths():
    """Merge duplicate project entries and remove forward-slash version."""
    config_path = Path.home() / '.claude.json'
    backup_path = Path.home() / f'.claude.json.backup.{datetime.now().strftime("%Y%m%d_%H%M%S")}'

    # Create backup
    print(f'Creating backup: {backup_path}')
    shutil.copy(config_path, backup_path)

    # Load config
    with open(config_path, 'r', encoding='utf-8') as f:
        data = json.load(f)

    backslash_path = r'C:\Users\klaus\Documents\GIT\LLM-ARENA'
    forward_slash_path = 'C:/Users/klaus/Documents/GIT/LLM-ARENA'

    projects = data.get('projects', {})

    if backslash_path not in projects or forward_slash_path not in projects:
        print('ERROR: Could not find both project entries')
        return False

    # Get both project configs
    bs_project = projects[backslash_path]
    fs_project = projects[forward_slash_path]

    # Merge disabled MCP servers
    bs_disabled = bs_project.get('disabledMcpServers', [])
    fs_disabled = fs_project.get('disabledMcpServers', [])

    # Combine disabled servers (union)
    merged_disabled = list(set(bs_disabled + fs_disabled))

    print(f'\nMerging configurations:')
    print(f'  Backslash disabled servers: {bs_disabled}')
    print(f'  Forward slash disabled servers: {fs_disabled}')
    print(f'  Merged disabled servers: {merged_disabled}')

    # Update backslash version with merged config
    if merged_disabled:
        bs_project['disabledMcpServers'] = merged_disabled
        print(f'\n[OK] Updated backslash version with merged disabled servers')

    # Remove forward-slash version
    del projects[forward_slash_path]
    print(f'[OK] Removed forward-slash duplicate')

    # Save updated config
    with open(config_path, 'w', encoding='utf-8') as f:
        json.dump(data, f, indent=2)

    print(f'\n[SUCCESS] Fixed duplicate project paths')
    print(f'[SUCCESS] Backup saved to: {backup_path}')

    return True

if __name__ == '__main__':
    success = fix_duplicate_paths()
    exit(0 if success else 1)
