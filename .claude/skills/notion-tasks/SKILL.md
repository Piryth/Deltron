---
name: notion-tasks
description: How to read and update IAS tickets in the Notion "Tasks" database — ticket lookup by TICKET-XX id, project membership check, Type/Status/MR properties, status transitions and comments. Use whenever the resolve-ticket workflow touches Notion.
user-invocable: false
---

# Notion — IAS tickets

## Where things live

Hierarchy: **Projet → Backlog → Tasks**. The Tasks database is shared by all projects.

| Object | Id |
|---|---|
| Tasks data source | `collection://1e082ad5-36ce-81c8-aeec-000bcd8488c1` |
| Backlog data source | `collection://1e082ad5-36ce-81fa-8deb-000bb186b263` |
| Project "IaC Automation System" (PROJECT-19) | page `42182ad536ce809d9811d67c025cac2e` |

Project backlogs (IAS/DEV = features, IAS/CI = releases, …) are listed in the project page's `Backlog` property. Fetch the project page to get the current list — do not hardcode it.

## Ticket properties used by the workflow

| Property | Type | Usage |
|---|---|---|
| `Id` (`userDefined:Id` in SQL) | auto id, shown `TICKET-17` | `TICKET-17` → `IAS-17` for branches, work dir, commits |
| `Nom` | title | branch slug, PR title |
| `Type` | select `FEATURE` / `FIX` | branch prefix and base. **Ignore the `Feature`/`Fix` Tags** — `Type` is the source of truth |
| `Status` | status | see transitions below |
| `MR` | url | set to the PR URL |
| `Backlog` | relation | project membership check |
| `Bloqué par` | relation | warn if any blocker is not `Terminé` |
| `Description`, page content, comments | text | the spec |
| `Priorité`, `Temps estimé (jH)`, `Due` | context for the plan |

## Find a ticket

Accept `TICKET-17`, `IAS-17`, `17` or a Notion URL.

- URL → `notion-fetch` it directly.
- Number → `notion-query-data-sources`, SQL mode:
  ```sql
  SELECT url, "Nom", "Type", "Status" FROM "collection://1e082ad5-36ce-81c8-aeec-000bcd8488c1"
  WHERE "userDefined:Id" = ?
  ```
  with `params: [17]`, then `notion-fetch` the url (with `include_discussions: true`) for content and comments; `notion-get-comments` for full threads.

## Checks before starting (stop and tell the user if one fails)

1. The ticket's `Backlog` is one of the project page's `Backlog` entries — otherwise it is not an IAS ticket.
2. `Type` is set (`FEATURE` or `FIX`).
3. `Status` is not `Terminé` / `Archivé`. If it is already `En cours`/`En review`/`MR ouverte`, look for `.claude/work/IAS-XX/state.json` and resume instead.
4. Every `Bloqué par` ticket is `Terminé` — otherwise warn and ask whether to continue.
5. Page content vs `Type` consistency (e.g. "cette feature" with `Type = FIX`) — ask.

## Status transitions (only the orchestrator writes them)

| When | Status |
|---|---|
| Ticket read, clarification starts | `Cadrage` |
| Plan written and validated | `En cours` |
| Review done, waiting for user approval | `En review` |
| Back to the implementer after review | `En cours` |
| PR created (also set `MR` = PR URL) | `MR ouverte` |
| PR merged | `Terminé` — done by the user (or a future GitHub Action), not by the agent |

Use `notion-update-page` on the ticket page with only the properties to change, e.g. `{"Status": "En cours"}` or `{"Status": "MR ouverte", "MR": "<url>"}`. Never touch other properties, never edit the page content, never delete anything.

## Comments

`notion-create-comment` on the ticket page, in French, short. Post one when:
- clarification changed or completed the scope (summary of the decisions — the spec stays in sync),
- the PR is opened (link + one-line summary).

Prefix every comment with `🤖 ` so agent comments are recognizable.
