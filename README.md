# IAS — IaC Automation System

Define your automation workflows as code in [CUE](https://cuelang.org), review the changes with a Terraform-style `plan`, and deploy them to a server that runs them.

> **Early development — not production ready.** Only a small part of the vision below is implemented today. See [Status](#status) and the [Roadmap](#roadmap) for what works and what does not. Do not expose the server to an untrusted network (see [Security](#security)).

[![License: AGPL v3](https://img.shields.io/badge/License-AGPL_v3-blue.svg)](LICENCE.md)

## Why IAS

IAS is built around three ideas. For each one, here is where the project actually stands.

1. **Declarative, IaC-first.** Workflows live in a CUE project in your repository. `iascli plan` shows the diff between your repository and the server, `iascli apply` deploys it. *Available today* for a single trigger type and a single node type.
2. **Modular.** Triggers (what starts a workflow) and nodes (what a workflow does) are meant to be pluggable. The server has a registry for each, but only one trigger (`cron`) and one node (`command`) exist, and they are registered in Go code at compile time. *Foundations only* — see the [Roadmap](#roadmap).
3. **Mathematically sound.** Workflows are validated with CUE unification (values and constraints can only be narrowed, never silently overridden), and are meant to be hierarchical DAGs without loops. *Partially implemented*: the CUE schema is enforced, but there is no DAG validation and the graph is not executed yet — see [Status](#status).

## Status

| Available today | Not yet |
|---|---|
| CUE project validated against an embedded schema | Executing a full graph: **only the `entrypoint` node runs**, `on_success` is parsed but ignored |
| `iascli plan`: CREATE / UPDATE / DELETE diff between the local CUE project and the server | DAG validation (no cycle check, no check that `entrypoint` / `on_success` reference existing nodes) |
| `iascli apply [--auto-approve]` | Passing data between nodes |
| `iascli list workflows [--id]` | More trigger types and node types; custom nodes without recompiling the server |
| `cron` trigger (5-field cron expressions) | CUE schema derived from the registries (it hard-codes `cron` and `command` today) |
| `command` node (runs a shell command on the server host) | Persistent execution history and status (a successful run only logs its output to the server log; a failing run only logs its error, and its output, stderr included, is lost) |
| Workflows stored in PostgreSQL, triggers restored at server start | TLS and authentication on the gRPC API |
| gRPC server with reflection enabled | Multiple projects / users per server (one repository and one user per server) |
| | Container image for the server and deployment manifests (only a local PostgreSQL `docker-compose` exists) |

## Quickstart

### Prerequisites

- Go 1.26
- `protoc` with `protoc-gen-go` and `protoc-gen-go-grpc` (the generated `.pb.go` files are not committed)
- Docker (for the local PostgreSQL)

### 1. Start PostgreSQL

`docker-compose.local.yml` starts a `postgres:17-alpine` container on port `5432`. It reads an `.env.local` file that you must create at the repository root (it is git-ignored). It should define:

```
POSTGRES_USER=...
POSTGRES_PASSWORD=...
POSTGRES_DB=...
```

If you use the defaults the server expects (`app_user` / `changeme` / `app_db`, see `internal/config/config.go`), you do not need to set `DATABASE_URL` later. These are development defaults only: pick your own credentials for anything else.

```bash
docker compose -f docker-compose.local.yml up -d
```

### 2. Build

```bash
make proto   # generate the gRPC code from api/proto/workflow.proto
make build   # builds ./ias (server) and ./iascli (CLI)
```

### 3. Run the server

```bash
./ias
```

The server is configured with environment variables:

| Variable | Default |
|---|---|
| `DATABASE_URL` | `postgres://app_user:changeme@localhost:5432/app_db?sslmode=disable` |
| `GRPC_PORT` | `50051` |

At startup it connects to PostgreSQL, creates the schema if needed, restarts the triggers of the stored workflows, and listens on `GRPC_PORT`.

### 4. Write a CUE project

`iascli` reads the CUE project in the **current directory**. Create a directory with this layout (a similar example lives in [`docs/example_repo/`](docs/example_repo); `workflows/do_echo.cue` is the safe one to start from, as `workflows/create_file.cue` contains a machine-specific absolute path that you must adjust before applying it):

```
my-workflows/
├── cue.mod/
│   └── module.cue
├── main.cue
└── workflows/
    └── echo.cue
```

`cue.mod/module.cue`:

```cue
module: "example.com/my-workflows"
language: version: "v0.17.1"
```

`main.cue`:

```cue
package ias

server: address: "localhost:50051"
```

`workflows/echo.cue`:

```cue
package ias

workflows: "echo": {
	name:        "Echo every minute"
	description: "Prints a greeting"
	trigger: {
		type: "cron"
		config: schedule: "* * * * *"
	}
	graph: {
		entrypoint: "say_hello"
		nodes: "say_hello": {
			type: "command"
			config: command: "echo 'Hello world'"
		}
	}
}
```

### 5. Plan, apply, list

The server must be running: the CLI dials it with a 10 s timeout, then exits with an error. The `server.address` of your CUE project must match the server's `GRPC_PORT` (both default to `50051`).

Run these from the CUE project directory (use the path to the `iascli` binary you built):

```bash
iascli plan                  # show what would change (nothing is modified)
iascli apply                 # show the plan, then ask for confirmation: type "yes"
iascli apply --auto-approve  # skip the confirmation
iascli list workflows        # list the workflows deployed on the server (`ls` is an alias of `list`)
iascli list workflows --id echo
iascli ls workflows          # same as `iascli list workflows`
```

If a workflow disappears from your CUE project, `iascli plan` shows a DELETE and `iascli apply` removes it from the server. This does not work for the last workflow: `plan` and `apply` stop with an error when the CUE project defines no workflow, so the last deployed workflow cannot be deleted this way.

When a workflow runs, a successful run logs its output to the server log. A failing run only logs its error: its output (stderr included) is currently lost.

More in the [documentation](docs/README.md): [CLI reference](docs/reference/cli/iascli.md), [CUE project configuration](docs/reference/configuration.md), [deploying workflows](docs/how-to/deploy-workflows.md).

## Workflow definition

The schema is embedded in the CLI: [`internal/cli/parser/schema.cue`](internal/cli/parser/schema.cue).

| Field | Required | Description |
|---|---|---|
| `server.address` | no | gRPC address of the server. Default `localhost:50051`. |
| `workflows.<id>` | - | One entry per workflow. The key is the workflow ID. |
| `name` | yes | Display name. |
| `description` | no | Free text. Default empty. |
| `trigger.type` | yes | Only `"cron"` is accepted. |
| `trigger.config.schedule` | yes | Cron expression with 5 fields, e.g. `"* * * * *"`. |
| `graph.entrypoint` | yes | ID of the node to start from. |
| `graph.nodes.<id>` | - | One entry per node. The key is the node ID. |
| `type` (node) | yes | Only `"command"` is accepted. |
| `config.command` (node) | yes | Shell command, run with `sh -c` on the server host. |
| `on_success` (node) | no | ID of the next node. **Parsed but not executed yet**: only the `entrypoint` node runs. |

## Architecture

IAS follows a hexagonal (ports and adapters) architecture.

```
 CUE project
      |
      v
 +---------+  gRPC (AutomateService)   +---------------------------------------------+
 | iascli  | ------------------------> | ias (server)                                |
 | plan    |  ApplyWorkflow            |                                             |
 | apply   |  DeleteWorkflow           |  grpcadapter                                |
 | list    |  ListWorkflows            |       |                                     |
 +---------+                           |       v                                     |
                                       |  workflowService                            |
                                       |     |            |               |          |
                                       |     v            v               v          |
                                       |  WorkflowRepo  TriggerRegistry  NodeRegistry|
                                       |     |            |               |          |
                                       |     v            v               v          |
                                       |  postgres      cron trigger    command node |
                                       |  adapter                           |        |
                                       |     |                              v        |
                                       |     |                       command runner  |
                                       +-----|---------------------------------------+
                                             v
                                         PostgreSQL
```

```
cmd/
  ias/                       server entry point and wiring (registers triggers and nodes)
  iascli/                    CLI entry point
api/proto/                   gRPC service definition (workflow.proto)
internal/
  core/
    domain/                  domain types, no project imports
    ports/                   interfaces (repository, service, node executor, trigger, command runner)
    services/                workflowService, node and trigger registries
  adapters/
    primary/
      grpcadapter/           gRPC handler (drives the core)
      triggers/              cron trigger
    secondary/
      postgres/              WorkflowRepository on PostgreSQL (sqlc)
      nodes/                 command node
      runner/                OS command runner
  cli/                       Cobra commands: plan, apply, list
    parser/                  CUE loading and embedded schema.cue
  config/                    server configuration from environment variables
```

Dependencies point inward: `domain` imports nothing from the project, `ports` only depends on `domain`, `services` depend on `ports`, and adapters depend on the core, never the other way around.

### Security

The gRPC connection between `iascli` and `ias` uses **no TLS and no authentication**, and the `command` node runs arbitrary shell commands on the server host. Anyone who can reach the server port can run commands on that machine. Run it only on a trusted local machine or network.

## Roadmap

No dates; items are not ordered within a group.

**Engine**
- [x] Cron trigger and `command` node
- [x] Store workflows in PostgreSQL and restore triggers at startup
- [ ] Execute the whole graph by following `on_success` (only the `entrypoint` runs today)
- [ ] Validate workflows as DAGs: no cycles, existing `entrypoint` and `on_success` targets
- [ ] Pass data between nodes

**Extensibility**
- [ ] More trigger types and node types
- [ ] Derive the CUE schema from the trigger and node registries instead of hard-coding it
- [ ] Custom nodes without recompiling the server

**Operations**
- [ ] Persistent execution history and status (today: server log only, and the output of failing runs is lost)
- [ ] TLS and authentication on the gRPC API
- [ ] Container image for the server and deployment manifests (cloud native)
- [ ] Multiple projects / users per server

**Tooling**
- [x] `iascli plan`, `apply` and `list workflows`
- [x] `make test`: build, vet, unit tests and generated CLI reference check, run by CI
- [x] Reference documentation in [`docs/`](docs/README.md), CLI reference generated from the code

## Contributing

The project uses git-flow:

- Long-lived branches: `main` (releases) and `develop` (integration).
- Ticket branches are named `feature/IAS-<n>-<slug>`, `fix/IAS-<n>-<slug>` or `chore/IAS-<n>-<slug>` (CI/CD, agents, tooling). Features and chores start from `develop`; fixes start from a `release/*` or `hotfix/*` branch. The pull request targets the branch you started from.
- Commits follow [Conventional Commits](https://www.conventionalcommits.org) (`feat(cli): ...`, `fix(parser): ...`, `docs: ...`).
- Run the tests before opening a pull request: `make test`
- After changing a command, run `make docs` and commit the regenerated `docs/reference/cli/`; update the hand-written pages of [`docs/`](docs/README.md) in the same pull request.
- After changing `api/proto/workflow.proto`, run `make proto`. The generated `.pb.go` files are git-ignored.

## License

IAS is licensed under the GNU Affero General Public License v3. See [LICENCE.md](LICENCE.md).
