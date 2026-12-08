.PHONY: proto build-server build-cli build clean run-server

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