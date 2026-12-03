#!/usr/bin/env bash
# PostToolUse(Edit|Write|MultiEdit) — format Go and CUE files in place. Never blocks.
path=$(jq -r '.tool_input.file_path // ""')
[[ -f "$path" ]] || exit 0
case "$path" in
  *.pb.go) ;;
  *.go)  gofmt -w "$path" 2>/dev/null ;;
  *.cue) command -v cue >/dev/null && cue fmt "$path" 2>/dev/null ;;
esac
exit 0
