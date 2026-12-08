# IAS documentation

Organised by need, following [Diátaxis](https://diataxis.fr/). To get started,
follow the Quickstart of the [project README](../README.md).

| Section | For | Pages |
|---|---|---|
| How-to guides | doing a task | [Deploy and inspect workflows](how-to/deploy-workflows.md) |
| Reference | looking up an exact behaviour | [CLI reference](reference/cli/iascli.md) · [CUE project configuration](reference/configuration.md) |
| Explanation | understanding the design | [Architecture](explanation/architecture.md) |

Example CUE project: [`example_repo/`](example_repo).

## Maintaining these pages

- `reference/cli/` is **generated** from the Cobra commands: never edit it by
  hand. Change the command, then run `make docs` and commit the result.
  `make docs-check` (part of `make test` and of CI) fails when it is out of date.
- Every other page is written by hand. A change to `internal/cli/`, to the CUE
  schema or to user-visible server behaviour updates the matching page in the
  same pull request.
