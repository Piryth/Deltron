.PHONY: proto build-server build-cli build clean run-server docs docs-check test

proto:
	protoc --go_out=. --go_opt=module=piryth/ias --go-grpc_out=. --go-grpc_opt=module=piryth/ias api/proto/workflow.proto

build-server:
	go build -o ias ./cmd/ias/

build-cli:
	go build -o iascli ./cmd/iascli/

build: build-server build-cli

run-server:
	go run ./cmd/ias/

clean:
	rm -f ias iascli

# CLI reference, generated from the Cobra commands
docs:
	go run ./cmd/docgen -out docs/reference/cli

# Fails when the regenerated CLI reference differs from the staged/committed one
docs-check: docs
	@if ! git diff --quiet -- docs/reference/cli || \
		[ -n "$$(git ls-files --others --exclude-standard -- docs/reference/cli)" ]; then \
		git status --short -- docs/reference/cli; \
		echo "docs/reference/cli is out of date: run 'make docs' and stage the result"; \
		exit 1; \
	fi

test:
	go build ./...
	go vet ./...
	go test ./...
	$(MAKE) docs-check
