---
name: gitflow
description: IAS git-flow rules — ticket branch naming (feature/IAS-XX-slug, fix/IAS-XX-slug), base branch selection, PR target, and the git commands allowed. Use when creating a ticket branch, choosing a base or PR target, or pushing.
user-invocable: false
---

# Git-flow for IAS tickets

Long-lived branches: `main` (releases, tagged `vX.Y.Z`), `develop` (integration). Short-lived: `release/X.Y.Z`, `hotfix/X.Y.Z` (managed by `.github/workflows/gitflow-*.yml`), and ticket branches below.

## Branch name

`<prefix>/IAS-<n>-<slug>`

- `<n>`: number of the Notion id (`TICKET-17` → `IAS-17`).
- `<prefix>`: `feature` if `Type = FEATURE`, `fix` if `Type = FIX`, `chore` if the branch is about CI/CD, agents or other related subjects
- `<slug>`: ticket `Nom`, lowercased, accents removed, every non `[a-z0-9]` run → `-`, trimmed of `-`, cut to 40 chars on a word boundary.

Example: `TICKET-17` "List workflow" (FEATURE) → `feature/IAS-17-list-workflow`.

## Base branch and PR target

| Type | Base | PR target |
|---|---|---|
| FEATURE | `develop` | `develop` |
| FIX | a `release/*` or `hotfix/*` branch | that same branch |

For a FIX: if the ticket does not name the base branch, list candidates with
`git fetch origin` then `git branch -r --list 'origin/release/*' 'origin/hotfix/*'`
and **ask the user** which one (even if there is only one). If there is none, stop: a release or hotfix must first be started with the `gitflow-release-start` / `gitflow-hotfix` workflows.

## Creating the branch

```bash
git status --porcelain          # must be clean of unrelated changes — never stash/reset them, report instead
git fetch origin
git switch -c <branch> origin/<base>   # or `git switch <branch>` if it already exists
git branch --show-current       # verify
```

## Pushing

`git push -u origin <ticket-branch>` only. Never push to `main`, `develop`, `release/*`, `hotfix/*`, never force, never delete remote branches. Merging is done through the PR on GitHub.

## Forbidden (blocked by hooks anyway)

`reset --hard`, `push --force*`, `clean -f`, `branch -D`, `checkout -- .`, `restore <file>`, `stash drop/clear`, `rebase`, `commit --amend`, `commit --no-verify`. If one seems necessary, stop and ask the user to do it.
