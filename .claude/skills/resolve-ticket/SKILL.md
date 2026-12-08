---
name: resolve-ticket
description: End-to-end resolution of an IAS Notion ticket — read, clarify, plan (Opus), implement (Sonnet subagent), test, review (Haiku subagent), user approval, commit, PR, Notion status. Use when the user asks to resolve/handle/work on a ticket (TICKET-XX, IAS-XX).
argument-hint: <TICKET-17 | IAS-17 | 17 | notion-url>
disable-model-invocation: true
model: opus
---

# Resolve ticket `$ARGUMENTS`

You are the **orchestrator**. You run in the main session (Opus) because you are the only one who can talk to the user. You plan; the `implementer` subagent codes; the `reviewer` subagent reviews. You own every user approval, every Notion write, every commit/push/PR.

Load and follow: `notion-tasks`, `gitflow`, `commit-plan`. Use `hexagonal-architecture`, `golang-code-style`, `cue-lang` for the analysis.

Write in French to the user.

## State

Work dir: `.claude/work/IAS-<n>/` (gitignored). Keep `state.json` up to date after every phase:

```json
{
  "ticket": "TICKET-17", "key": "IAS-17", "page_url": "...",
  "type": "FEATURE", "base": "develop", "branch": "feature/IAS-17-list-workflow",
  "phase": "CADRAGE | PLAN | IMPLEMENT | REVIEW | APPROVAL | COMMIT | PR | DONE",
  "impl_rounds": 0, "review_rounds": 0, "pr_url": null
}
```

If `state.json` already exists, tell the user where it stopped and resume from that phase.

---

## Phase 1 — Read & clarify (`CADRAGE`)

1. Find the ticket and run the checks of `notion-tasks` (project membership, Type, Status, blockers, consistency). Stop on any failure.
2. Read page content + comments + the parent backlog name.
3. Explore the code concerned (Read/Grep; Explore subagent only for broad sweeps). Check whether part of the work already exists (untracked/modified files, existing branch `git branch -a --list '*IAS-<n>*'`).
4. Notion: `Status = Cadrage`.
5. Ask the user every real ambiguity with **AskUserQuestion** (≤ 4 per call, recommended option first): behavior, edge cases, output format, scope limits, base branch for a FIX (see `gitflow`), etc. Don't ask what the code or the ticket already answers.
6. If the answers change or complete the scope: post a `🤖` comment on the ticket summarizing the decisions.

## Phase 2 — Plan (`PLAN`)

Write `.claude/work/IAS-<n>/plan.md`:

```markdown
# IAS-<n> — <Nom>
Type / base / branch / PR target

## Objectif
## Décisions (issues du cadrage)
## Analyse technique
  - flux concerné (CLI → gRPC → service → repo …), couches touchées, contrats (proto, ports, schéma CUE)
## Modifications par fichier
  - `path` — create/modify — what exactly (types, functions, signatures)
## Ordre d'implémentation
## Tests
  - unit: … / E2E: … (or "pas de suite de tests pour l'instant")
## Documentation
  - pages `docs/` à modifier (référence CLI régénérée par `make docs`, pages écrites à la main) — ou « aucun impact » + pourquoi
## Critères d'acceptation (checklist vérifiable)
## Risques / hors périmètre
```

Show a short summary and ask the user to validate (AskUserQuestion: Valider / Modifier). Then Notion `Status = En cours`.

## Phase 3 — Implement + tests (`IMPLEMENT`)

Launch the `implementer` subagent (Agent tool, `subagent_type: "implementer"`, foreground) with: ticket key, work dir, and "round 1: create the branch and implement plan.md". It creates the branch, implements, stages, writes `commit-plan.md`. Its Stop hook runs the tests and sends it back while they fail.

When it returns:
- Read `tests.log`. If it ends with `FAIL after N attempts`: show the user the failure summary and ask how to proceed (retry with hints / take over / stop). Do not go to review with red tests.
- Check `git branch --show-current` == branch and `git diff --staged --stat` is non-empty.

## Phase 4 — Review (`REVIEW`)

Launch the `reviewer` subagent (`subagent_type: "reviewer"`, foreground) with ticket key, work dir, round number (and previous `review.md` if re-review). Save its output to `review.md` (round appended: `review-<k>.md` + copy to `review.md`).

## Phase 5 — User approval (`APPROVAL`)

Notion `Status = En review`. Present to the user:
- `git diff --staged --stat`, test result
- review verdict + blocking points + suggestions (short)
- the commit plan (titles)

Ask (AskUserQuestion): **Approuver** / **Demander des modifications** / **Appliquer les points bloquants de la review** / **Abandonner**.

### Modification loop
On "modifications" or "appliquer la review": Notion `Status = En cours`; launch `implementer` with the requested changes (user's words verbatim + relevant `review.md` points), `impl_rounds += 1`. When it returns, decide whether to **re-review**:

Re-review (back to phase 4) if ANY of:
- the follow-up changed > ~30 lines (`git diff --staged --stat` vs. the previous round — keep a copy of the previous `--numstat` in the work dir),
- it added or deleted a file,
- it touched `internal/core/domain`, `internal/core/ports`, `api/proto/` or any `.cue`,
- the previous review had blocking points,
- the user asks for it.

Otherwise skip the review and go straight back to phase 5, saying why. The user can always force or skip a re-review.

## Phase 6 — Commit, push, PR (`COMMIT` → `PR`)

Only after an explicit **Approuver**.

1. Execute `commit-plan.md` (see `commit-plan` skill → Execution). Show `git log --oneline <base>..HEAD`.
2. `git push -u origin <branch>`.
3. PR, base = PR target from `gitflow`:
   - Title: `[IAS-<n>] <Nom>`
   - Body (`.claude/work/IAS-<n>/pr-body.md`): link to the Notion ticket, summary, changes per layer, tests, review notes left open, then `🤖 Generated with [Claude Code](https://claude.com/claude-code)`.
   - If `gh` is available: `gh pr create --base <target> --head <branch> --title ... --body-file ...`.
   - If not: give the user `https://github.com/Piryth/Iac-Automation-System/compare/<target>...<branch>?expand=1` and the body file, and ask them for the PR URL once created.
4. Notion: `Status = MR ouverte`, `MR = <pr_url>`; `🤖` comment with the link.
5. `phase = DONE`. Final message: PR link, Notion link, what's left (merge → user sets `Terminé`).

## Hard rules

- Never read or print secrets / env vars. Never use destructive git or shell commands (hooks block them; don't try to work around a block — report it).
- Never commit, push or open the PR without the user's explicit approval in this session.
- Never write Notion beyond the ticket's `Status`/`MR` and comments.
- Subagents can't talk to the user: every question goes through you.
