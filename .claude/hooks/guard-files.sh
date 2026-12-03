#!/usr/bin/env bash
# PreToolUse(Read|Edit|Write|MultiEdit|NotebookEdit|Grep|Glob)
#   - no access to secret files (.env, keys, credentials)
#   - code edits only on a dedicated feature/* or fix/* branch
#   - edits to the agentic config itself (.claude/settings*.json, .claude/hooks/) need user approval
set -euo pipefail

input=$(cat)
tool=$(jq -r '.tool_name // ""' <<<"$input")
path=$(jq -r '.tool_input.file_path // .tool_input.notebook_path // .tool_input.path // ""' <<<"$input")
# Glob: `pattern` is a path glob. Grep: `pattern` is a content regex (harmless), `glob` filters files.
if [[ "$tool" == "Glob" ]]; then
  pattern=$(jq -r '.tool_input.pattern // ""' <<<"$input")
else
  pattern=$(jq -r '.tool_input.glob // ""' <<<"$input")
fi
root="${CLAUDE_PROJECT_DIR:-$(pwd)}"

deny() { echo "BLOQUÉ par guard-files: $1" >&2; exit 2; }
ask() {
  jq -n --arg r "$1" '{hookSpecificOutput:{hookEventName:"PreToolUse",permissionDecision:"ask",permissionDecisionReason:$r}}'
  exit 0
}

is_secret() {
  local p="$1" base
  base=$(basename -- "$p")
  [[ "$base" == ".env.example" ]] && return 1
  [[ "$base" == .env || "$base" == .env.* || "$base" == *.env ]] && return 0
  [[ "$base" == *.pem || "$base" == *.key || "$base" == *.p12 || "$base" == *.pfx ]] && return 0
  [[ "$base" == id_rsa* || "$base" == id_ed25519* || "$base" == .netrc || "$base" == .pgpass ]] && return 0
  [[ "${base,,}" == *secret* || "${base,,}" == *credential* ]] && return 0
  return 1
}

# --- Secrets (all tools) -----------------------------------------------------
[[ -n "$path" ]] && is_secret "$path" && deny "fichier de secrets ($path)"
[[ -n "$pattern" ]] && grep -qiE '(^|[/*])\.env|secret|credential|\.pem|\.key' <<<"$pattern" \
  && ! grep -q '\.env\.example' <<<"$pattern" && deny "motif ciblant des secrets ($pattern)"

case "$tool" in Edit|Write|MultiEdit|NotebookEdit) ;; *) exit 0 ;; esac

# --- Agentic config: never silently edited by an agent ----------------------
rel="${path#"$root"/}"
case "$rel" in
  .claude/settings.json|.claude/settings.local.json|.claude/hooks/*|.claude/agents/*|.claude/skills/*)
    ask "Modification de la configuration agentique ($rel)" ;;
  .claude/work/*) exit 0 ;;  # plan / review / state files, any branch
esac

# Files outside the repo (scratchpad, memory…) are not concerned by branch rules
[[ "$path" == "$root"/* || "$path" != /* ]] || exit 0

# --- Dedicated branch required for code changes ------------------------------
branch=$(git -C "$root" branch --show-current 2>/dev/null || true)
if [[ ! "$branch" =~ ^(feature|fix|chore)/IAS-[0-9]+ ]]; then
  deny "modification de code interdite sur '$branch'. Crée d'abord la branche du ticket (feature/IAS-XX-slug ou fix/IAS-XX-slug)."
fi
exit 0
