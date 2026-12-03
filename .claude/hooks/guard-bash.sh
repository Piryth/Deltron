#!/usr/bin/env bash
# PreToolUse(Bash) — blocks destructive git/shell commands and secret/env access.
# Usage: guard-bash.sh [--role implementer|reviewer]
#   no role     : global rules (all agents, main session)
#   implementer : + no commit / push / PR
#   reviewer    : read-only git + go vet only
# Exit 2 = block, stderr is shown to the agent.
set -euo pipefail

role=""
[[ "${1:-}" == "--role" ]] && role="${2:-}"

cmd=$(jq -r '.tool_input.command // ""')
[[ -z "$cmd" ]] && exit 0

deny() {
  echo "BLOQUÉ par guard-bash: $1" >&2
  echo "Commande: $cmd" >&2
  echo "Si c'est vraiment nécessaire, demande à l'utilisateur de le faire lui-même." >&2
  exit 2
}

has() { grep -qE -- "$1" <<<"$cmd"; }

# --- Destructive git ---------------------------------------------------------
has 'git[[:space:]]+reset[[:space:]].*--hard'                              && deny "git reset --hard"
has 'git[[:space:]]+push(.*[[:space:]])?(--force|--force-with-lease|-[a-zA-Z]*f)([[:space:]=]|$)' && deny "git push --force"
has 'git[[:space:]]+push[[:space:]].*[[:space:]]\+[^[:space:]]+'           && deny "git push +refspec (force)"
has 'git[[:space:]]+push[[:space:]].*(--delete|--mirror|[[:space:]]:[^[:space:]]+)' && deny "suppression de branche distante"
has 'git[[:space:]]+push[[:space:]].*[[:space:]](main|develop|release/[^[:space:]]*|hotfix/[^[:space:]]*)([[:space:]]|$)' \
  && deny "push direct sur une branche protégée (main/develop/release/hotfix) — passer par une PR"
has 'git[[:space:]]+clean[[:space:]].*-[a-zA-Z]*f'                         && deny "git clean -f"
has 'git[[:space:]]+branch[[:space:]].*(-D|--delete[[:space:]]+--force|-d[[:space:]]+-f)' && deny "git branch -D"
has 'git[[:space:]]+(checkout|restore)[[:space:]]+(--[[:space:]]+)?\.([[:space:]]|$)' && deny "écrasement du working tree"
has 'git[[:space:]]+checkout[[:space:]].*[[:space:]]--[[:space:]]'         && deny "git checkout -- <fichiers> (perte de modifications)"
has 'git[[:space:]]+restore[[:space:]]' && ! has 'git[[:space:]]+restore[[:space:]]+--staged' && deny "git restore (perte de modifications)"
has 'git[[:space:]]+stash[[:space:]]+(drop|clear)'                         && deny "git stash drop/clear"
has 'git[[:space:]]+(rebase|filter-branch|filter-repo|replace)'            && deny "réécriture d'historique"
has 'git[[:space:]]+commit[[:space:]].*(--amend|--no-verify)'              && deny "commit --amend / --no-verify"
has 'git[[:space:]]+(update-ref[[:space:]]+-d|tag[[:space:]]+-d|reflog[[:space:]]+(expire|delete)|gc[[:space:]].*--prune)' && deny "suppression de refs"

# --- Destructive shell -------------------------------------------------------
has '(^|[;&|[:space:]])rm[[:space:]]+-[a-zA-Z]*[rR]'                       && deny "rm récursif"
has '(^|[;&|[:space:]])(sudo|su|dd|mkfs[.a-z0-9]*|shred|chown)([[:space:]]|$)' && deny "commande système dangereuse"
has 'chmod[[:space:]]+-R'                                                  && deny "chmod -R"
has '(curl|wget)[^|]*\|[[:space:]]*(ba|z)?sh'                              && deny "exécution d'un script distant"
has 'docker[[:space:]]+(system|volume|image|container)[[:space:]]+prune'   && deny "docker prune"
has 'docker[[:space:]]+compose[[:space:]].*down[[:space:]].*-v'            && deny "suppression des volumes docker"

# --- Secrets & environment variables ----------------------------------------
has '(^|[;&|[:space:]])(env|export[[:space:]]+-p|set)([[:space:]]*($|[;&|]))' && deny "lecture des variables d'environnement"
has '(^|[;&|[:space:]])printenv([[:space:]]|$)'                           && deny "lecture des variables d'environnement"
has '/proc/[^[:space:]]*/environ'                                          && deny "lecture de /proc/*/environ"
has '\$\{?[A-Za-z_]*(TOKEN|SECRET|PASSWORD|PASSWD|PASS|API_KEY|APIKEY|PRIVATE|CREDENTIAL|DSN|DATABASE_URL)' && deny "lecture d'une variable sensible"
if has '\.env([.][A-Za-z0-9_-]+)?([[:space:]"'"'"']|$)'; then
  has '\.env\.example' || deny "accès à un fichier .env"
fi
has '(\.pem|\.key|id_rsa|id_ed25519|\.netrc|\.pgpass|credentials)([[:space:]"'"'"']|$)' && deny "accès à un fichier de secrets"
has 'gh[[:space:]]+auth[[:space:]]+(token|status[[:space:]].*-t)'          && deny "lecture du token GitHub"
has 'git[[:space:]]+config[[:space:]].*(credential|token|password)'        && deny "lecture de credentials git"

# --- Role-specific -----------------------------------------------------------
case "$role" in
  implementer)
    has 'git[[:space:]]+(commit|push|merge|tag)'   && deny "l'implementer ne commit/push/merge pas — il stage et propose un plan de commit"
    has '(^|[;&|[:space:]])gh[[:space:]]'          && deny "l'implementer n'utilise pas gh"
    ;;
  reviewer)
    allowed='^[[:space:]]*(rtk[[:space:]]+)?(git[[:space:]]+(diff|log|show|status|branch|rev-parse|merge-base|ls-files)|go[[:space:]]+vet|gofmt[[:space:]]+-l|cue[[:space:]]+vet|cat|head|tail|wc|ls)([[:space:]]|$)'
    grep -qE -- "$allowed" <<<"$cmd" || deny "le reviewer est en lecture seule (git diff/log/show/status, go vet, gofmt -l, cue vet)"
    has '[;&|>]' && deny "le reviewer n'enchaîne pas de commandes ni de redirections"
    ;;
esac

exit 0
