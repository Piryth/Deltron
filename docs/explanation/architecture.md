# Architecture

## Declarative model

Workflows are **configuration**, kept in a Git repository as CUE files, not
objects edited in a UI. The CLI reconciles the server with the repository, the
same way `terraform plan` / `terraform apply` reconcile infrastructure:

```
CUE project ──iascli plan/apply──▶ gRPC ──▶ ias server ──▶ PostgreSQL
 (desired state)                              │
                                              └─ triggers (cron) ──▶ nodes (command)
```

1. `iascli` unifies the project with the embedded schema. CUE unification never
   overrides a value: two conflicting definitions are an error, not a "last one
   wins".
2. It fetches the deployed workflows (`ListWorkflows`) and diffs them with the
   local ones, by workflow ID.
3. `apply` sends one create, update or delete call per change.
4. The server stores the workflow and (re)starts its trigger. Triggers only live
   in memory: on startup the server restarts the triggers of every stored
   workflow.
5. When a trigger fires, the server runs the workflow's entrypoint node.

## Code layout (ports and adapters)

| Package | Role |
|---|---|
| `internal/core/domain` | Domain types (workflow, graph, node, trigger). No project or infra import. |
| `internal/core/ports` | Interfaces the core needs or offers (repository, service, node executor, trigger). |
| `internal/core/services` | Use cases, plus the node and trigger registries. |
| `internal/adapters/primary` | Inbound: gRPC handler, trigger implementations (cron). |
| `internal/adapters/secondary` | Outbound: PostgreSQL repository, node implementations, OS command runner. |
| `internal/cli` | `iascli` commands, CUE parser and embedded schema. |
| `api/proto` | gRPC contract between `iascli` and the server. |
| `cmd/ias`, `cmd/iascli` | Binaries: wiring only. |

Dependencies point inward: adapters depend on ports, never the reverse. New
node or trigger types are registered by name (`command`, `cron`) in
`cmd/ias/main.go`, and must also be allowed by the CUE schema.
