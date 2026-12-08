# CUE project configuration

`iascli` evaluates the CUE package in the **current directory**. Your files are
unified with the schema embedded in the binary
([`internal/cli/parser/schema.cue`](../../internal/cli/parser/schema.cue)), so a
value that does not match the schema fails at `iascli plan` / `iascli apply`
time, before anything is sent to the server.

## Project layout

```
my-project/
├── cue.mod/module.cue     # CUE module declaration
├── main.cue               # server address
└── workflows/
    └── echo.cue           # one or more workflows
```

Every `.cue` file must belong to `package ias`. A complete example lives in
[`docs/example_repo/`](../example_repo).

## `server`

| Field | Type | Default | Description |
|---|---|---|---|
| `server.address` | string | `"localhost:50051"` | gRPC address (`host:port`) of the IAS server. The connection is not encrypted. |

```cue
package ias

server: address: "localhost:50051"
```

## `workflows`

A map from workflow ID to workflow. The map key **is** the ID: `id` is set from
it and must not be written by hand.

```cue
workflows: "<workflow-id>": { ... }
```

| Field | Type | Required | Description |
|---|---|---|---|
| `name` | string | yes | Display name. |
| `description` | string | no (default `""`) | Free text, shown by `iascli list workflows`. |
| `trigger` | [trigger](#trigger) | yes | When the workflow runs. |
| `graph` | [graph](#graph) | yes | What the workflow runs. |

### `trigger`

| Field | Type | Description |
|---|---|---|
| `type` | `"cron"` | Only trigger type for now. |
| `config.schedule` | string | Cron expression with 5 fields (`minute hour day-of-month month day-of-week`), or a descriptor such as `@hourly` or `@every 10m`. Evaluated in the server's time zone. |

### `graph`

| Field | Type | Description |
|---|---|---|
| `entrypoint` | string | ID of the first node to run. Must be a key of `nodes`. |
| `nodes` | map of [node](#node) | The nodes, keyed by node ID (the key sets the node's `id`). |

### `node`

| Field | Type | Required | Description |
|---|---|---|---|
| `type` | `"command"` | yes | Only node type for now. |
| `config.command` | string | yes | Shell command, run with `sh -c` **on the server host**. |
| `on_success` | string | no | ID of the node to run after this one succeeds. |

> **Current limits.** The server only runs the `entrypoint` node: `on_success`
> is stored but not followed yet. Neither the schema nor the server checks that
> `entrypoint` and `on_success` point to existing nodes.

## Full example

```cue
package ias

workflows: "echos": {
	name: "Do echos"
	trigger: {
		type: "cron"
		config: schedule: "* * * * *"
	}
	graph: {
		entrypoint: "say_hello"
		nodes: {
			"say_hello": {
				type: "command"
				config: command: "echo 'Hello world'"
			}
		}
	}
}
```

## Validating without a server

```bash
cue vet ./...
```

`cue vet` only checks your files against each other. The schema is embedded in
`iascli`, so a schema violation is reported by `iascli plan`.
