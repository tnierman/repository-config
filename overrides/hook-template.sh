#!/usr/bin/env bash
# repository-config override enforcement hook
#
# This is a PreToolCall hook that prevents the agent from modifying
# files that are overridden in .repository-config.yaml.
#
# Installation:
#   1. Copy this script to .claude/hooks/override-guard.sh in your repo
#   2. Make it executable: chmod +x .claude/hooks/override-guard.sh
#   3. Add to .claude/settings.json:
#
#   {
#     "hooks": {
#       "PreToolCall": [
#         {
#           "matcher": "Edit|Write",
#           "hooks": [
#             {
#               "type": "command",
#               "command": ".claude/hooks/override-guard.sh"
#             }
#           ]
#         }
#       ]
#     }
#   }
#
# How it works:
#   - Receives the tool call JSON on stdin
#   - Extracts the target file_path from the tool input
#   - Checks it against overridden files in .repository-config.yaml
#   - Exit 0 = allow the edit
#   - Exit 2 = block the edit (message on stderr shown to the agent)
#
# Requirements:
#   - yq (https://github.com/mikefarah/yq) must be installed
#   - jq must be installed

set -euo pipefail

OVERRIDE_FILE=".repository-config.yaml"

if [ ! -f "$OVERRIDE_FILE" ]; then
    exit 0
fi

# Read the tool input from stdin
INPUT=$(cat)

# Extract file_path from the tool call
FILE_PATH=$(echo "$INPUT" | jq -r '.tool_input.file_path // .tool_input.file // empty' 2>/dev/null)

if [ -z "$FILE_PATH" ]; then
    exit 0
fi

# Make the path relative if it's absolute
if [[ "$FILE_PATH" == /* ]]; then
    REPO_ROOT=$(git rev-parse --show-toplevel 2>/dev/null || pwd)
    FILE_PATH="${FILE_PATH#"$REPO_ROOT"/}"
fi

# Extract all overridden file paths from the config
OVERRIDDEN_FILES=$(yq -r '.overrides[]?.files[]?' "$OVERRIDE_FILE" 2>/dev/null || true)

if [ -z "$OVERRIDDEN_FILES" ]; then
    exit 0
fi

while IFS= read -r override; do
    [ -z "$override" ] && continue

    # Exact match
    if [[ "$FILE_PATH" == "$override" ]]; then
        REASON=$(yq -r ".overrides[] | select(.files[] == \"$override\") | .reason" "$OVERRIDE_FILE" 2>/dev/null || echo "no reason given")
        echo "BLOCKED: '$FILE_PATH' is overridden in .repository-config.yaml" >&2
        echo "Reason: $REASON" >&2
        exit 2
    fi

    # Directory prefix match (e.g., override on "deploy/" blocks "deploy/foo.yaml")
    if [[ "$override" == */ ]] && [[ "$FILE_PATH" == "$override"* ]]; then
        REASON=$(yq -r ".overrides[] | select(.files[] == \"$override\") | .reason" "$OVERRIDE_FILE" 2>/dev/null || echo "no reason given")
        echo "BLOCKED: '$FILE_PATH' is under overridden path '$override' in .repository-config.yaml" >&2
        echo "Reason: $REASON" >&2
        exit 2
    fi
done <<< "$OVERRIDDEN_FILES"

exit 0
