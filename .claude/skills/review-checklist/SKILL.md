---
name: review-checklist
description: IAS code review checklist — hexagonal layering, Go error handling and style, gRPC/proto compatibility, CUE schema soundness, CLI behavior, tests, documentation, security. Use when reviewing a diff of this repository.
user-invocable: false
---

# IAS review checklist

Go through every section. Each failed **[B]** item is blocking; others are suggestions or nits.

## 1. Plan conformance
- [B] Every item of `plan.md` is implemented; nothing out of scope slipped in.
- [B] Edge cases listed in the ticket/plan are handled (e.g. usage printed on missing subcommand).

## 2. Hexagonal architecture
- [B] `internal/core/domain` imports no other project package and no infra lib (grpc, sql, cobra, cue).
- [B] `internal/core/ports` imports only `domain`.
- [B] Services (`internal/core/services`) depend on ports, never on adapters.
- [B] Adapters (`internal/adapters/primary|secondary`, `internal/cli`, `internal/parser`) depend inward only; no adapter → adapter import.
- New external dependency → behind a port, wired in `cmd/`.
- Mapping proto ↔ domain lives in the gRPC adapter (`mapper.go`), not in the domain.

## 3. Go
- [B] No ignored errors (`_ =` on an error, missing `if err != nil`); errors wrapped with context `fmt.Errorf("doing x: %w", err)`.
- [B] `context.Context` propagated from the entry point (gRPC handler, CLI command) to repositories; no `context.Background()` in the middle of a call chain.
- [B] No goroutine/resource leak (rows closed, conns closed, `defer` placed after the error check).
- [B] `go vet ./...` clean, `gofmt -l .` empty.
- Naming and style per `golang-code-style`; no dead code, no commented-out code, no stray debug prints.
- Exported identifiers that are part of a port or a public API have a doc comment.

## 4. gRPC / proto
- [B] No field number reused or changed, no field removed without `reserved`.
- [B] `.pb.go` not committed (gitignored).
- Proto changes are backward compatible unless the plan says otherwise.

## 5. CUE
- [B] Schema changes keep existing valid workflows valid (unless planned) — closed structs, constraints, defaults consistent.
- [B] `cue vet` passes on touched `.cue` files.
- No overriding of concrete values (unification must stay conflict-free).

## 6. CLI (`iascli`)
- Commands, aliases and flags match the ticket; `--help`/usage correct; exit code ≠ 0 on error; errors on stderr.

## 7. Tests
- New logic has unit tests when the plan asks for them; table-driven; no network/DB in unit tests.
- `tests.log` shows PASS.

## 8. Security
- [B] No secret, token, password or DSN in code, tests, fixtures or logs.
- [B] No `.env*` file staged.
- User input (CLI args, CUE files, gRPC requests) validated before use; SQL parameterized.

## 9. Documentation
- [B] `tests.log` PASS includes `make docs-check`: `docs/reference/cli/` matches the commands and is never edited by hand.
- [B] Every command, alias, flag or CUE field added, renamed or removed in the diff is reflected in the hand-written pages (`docs/how-to/`, `docs/reference/configuration.md`, `docs/explanation/`). Grep `docs/` for the old names.
- [B] Examples in touched pages are still valid: commands and flags exist, CUE snippets match `internal/cli/parser/schema.cue`, described behaviour matches the code (defaults, exit codes, limits).
- Every page listed in the plan's `Documentation` section is updated; a "no impact" claim is plausible given the diff.

## 10. Commit plan
- Messages follow `commit-plan`; each commit builds on its own; no file staged that does not belong to the ticket.
