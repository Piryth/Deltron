# CLAUDE.md

## Build & run

```bash
# Generate protobuf (requires protoc + protoc-gen-go + protoc-gen-go-grpc)
protoc --go_out=. --go_opt=module=piryth/ias --go-grpc_out=. --go-grpc_opt=module=piryth/ias api/proto/workflow.proto

# Build server and CLI
go build -o ias ./cmd/ias/
go build -o iascli ./cmd/iascli/

# Run server
./ias

# Run CLI (from a CUE project directory)
./iascli apply
```

## Architecture

Hexagonal (ports & adapters):
- `internal/core/domain/` — pure domain types, no imports
- `internal/core/ports/` — interfaces (ExecutionRepository, ExecutionService)
- `internal/parser/` — CUE parsing adapter, embeds schema.cue
- `internal/grpcserver/` — gRPC server adapter
- `internal/cli/` — Cobra CLI adapter
- `api/proto/` — protobuf service definition + generated code

## Key conventions

- Go 1.26.0, module `piryth/ias`
- IaC-first philosophy, mathematical soundness via CUE unification
- Minimal viable increments — get it working, then iterate
- Node types and trigger types will use a registry pattern (not yet implemented)
- `.pb.go` files are gitignored — regenerate with `protoc`
- Database: PostgreSQL; hexagonal ports allow swapping later
- License: AGPL v3