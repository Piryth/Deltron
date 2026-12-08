# Deploy and inspect workflows

All commands are run from the root of your CUE project (see
[configuration](../reference/configuration.md)) and talk to the server set in
`server.address`.

## Preview the changes

```bash
iascli plan
```

`plan` compares the workflows of your project with the ones deployed on the
server, matched by workflow ID, and prints one block per change, Terraform
style, followed by a `Plan: X to add, Y to change, Z to destroy.` summary:

| Symbol | Meaning |
|---|---|
| `+` | workflow exists locally only: it will be created |
| `~` | workflow differs: it will be updated in place (each changed field is shown as `old -> new`) |
| `-` | workflow exists on the server only: it will be destroyed |

Node order does not matter: two graphs with the same nodes are equal. When
nothing differs, `plan` prints `No changes.`

## Apply the changes

```bash
iascli apply
```

`apply` prints the same plan and, if there is at least one change, asks for
confirmation. Only `yes` is accepted; any other answer cancels. In scripts,
skip the prompt:

```bash
iascli apply --auto-approve
```

Changes are sent one by one. A failed change does not stop the others: the
command ends with a summary and a non-zero exit code, and the next
`iascli plan` shows what is left.

> The project is the source of truth: a workflow deployed on the server but
> missing from your project is **deleted** by `apply`. Exception: `plan` and
> `apply` stop with an error when the project defines no workflow, so the last
> deployed workflow cannot be deleted this way.

## List deployed workflows

```bash
iascli list workflows        # or: iascli ls workflows
iascli list workflows --id echos
```

Prints `ID`, `NAME`, `TRIGGER`, `NODES` and `DESCRIPTION`, sorted by ID.
`--id` fails if the workflow does not exist.

## See also

- [CLI reference](../reference/cli/iascli.md)
