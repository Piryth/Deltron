---
name: commit-plan
description: Format of the IAS commit plan (.claude/work/<TICKET>/commit-plan.md) and commit messages — conventional commits with project scopes and a TICKET ref. Use when staging work for a ticket or when committing it.
user-invocable: false
---

# Commit plan

The implementer stages the work and writes `.claude/work/<TICKET>/commit-plan.md`. The orchestrator executes it after user approval.

## Message format (conventional commits, as in the history)

```
<type>(<scope>): <subject>

<body: why + what, wrapped at 72>

Refs: TICKET-<n>
Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
```

- `type`: `feat`, `fix`, `refactor`, `test`, `docs`, `chore`, `build`, `ci`
- `scope` (optional): `cli`, `rpc`, `proto`, `parser`, `cue`, `domain`, `ports`, `services`, `repo`, `triggers`, `config`, `ci`
- `subject`: English, imperative, lowercase, no final dot, ≤ 60 chars
- Breaking change on proto/CUE schema/CLI flags: `!` after the scope and a `BREAKING CHANGE:` footer

## Granularity

One commit per coherent step that builds on its own. Typical split for a feature: `proto` → `domain/ports/services` → adapters (`grpc`, `repo`) → `cli` → tests. A small ticket = one commit. Commits are file-grained (no partial hunks).

## commit-plan.md template

````markdown
# Commit plan — IAS-17

## 1. feat(proto): add ListWorkflows rpc
Files:
- api/proto/workflow.proto

```
feat(proto): add ListWorkflows rpc

...

Refs: TICKET-17
Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
```

## 2. feat(cli): add `list workflows` command
Files:
- internal/cli/list.go
- internal/cli/root.go
...
````

## Execution (orchestrator only, after approval)

For each commit in order:
```bash
git restore --staged .                 # first commit only: unstage everything (keeps the changes)
git add <files of commit k>
git diff --staged --stat               # check
git commit -F .claude/work/<TICKET>/commit-<k>.txt
```
Write each message to `commit-<k>.txt` first; never `--amend`, never `--no-verify`. At the end `git status` must show no leftover change belonging to the ticket.
