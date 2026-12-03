#!/usr/bin/env bash
# Stop hook of the `implementer` subagent: the agent cannot finish while tests fail.
#   - `make test` if the target exists (unit + E2E), otherwise go build + go vet + go test
#   - exit 2 => the agent is sent back to work with the failure output
#   - after MAX_ATTEMPTS failures in a row, lets it stop and records the failure
#     in .claude/work/<TICKET>/tests.log so the orchestrator can escalate to the user
set -uo pipefail

MAX_ATTEMPTS=5
root="${CLAUDE_PROJECT_DIR:-$(pwd)}"
cd "$root" || exit 0

branch=$(git branch --show-current 2>/dev/null || true)
ticket=$(grep -oE 'IAS-[0-9]+' <<<"$branch" | head -1)
[[ -z "$ticket" ]] && exit 0   # not on a ticket branch: nothing to enforce

work="$root/.claude/work/$ticket"
mkdir -p "$work"
log="$work/tests.log"
counter="$work/.test-attempts"

if make -n test >/dev/null 2>&1; then
  suite="make test"
  make test >"$log" 2>&1
else
  suite="go build ./... && go vet ./... && go test ./...  (pas encore de cible make test)"
  { go build ./... && go vet ./... && go test ./...; } >"$log" 2>&1
fi
status=$?

if [[ $status -eq 0 ]]; then
  rm -f "$counter"
  echo "PASS — $suite" >>"$log"
  exit 0
fi

attempts=$(( $(cat "$counter" 2>/dev/null || echo 0) + 1 ))
echo "$attempts" >"$counter"

if (( attempts >= MAX_ATTEMPTS )); then
  rm -f "$counter"
  echo "FAIL after $attempts attempts — $suite" >>"$log"
  echo "Tests toujours en échec après $attempts tentatives. Arrête-toi et rapporte l'échec (voir $log)." >&2
  exit 0
fi

{
  echo "Les tests échouent (tentative $attempts/$MAX_ATTEMPTS) — $suite"
  echo "Corrige puis termine à nouveau. Sortie (fin) :"
  tail -n 60 "$log"
} >&2
exit 2
