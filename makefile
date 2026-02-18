SERVICE_NAME ?= service-name

.PHONY: init clean tree

init:
	@echo "🚀 Initializing $(SERVICE_NAME)..."
	mkdir -p \
	cmd/server \
	internal/config \
	internal/handlers/http \
	internal/service \
	internal/repository \
	internal/models \
	internal/middleware \
	internal/proto \
	migrations \
	scripts \
	api

	touch \
	cmd/server/main.go \
	internal/config/config.go \
	internal/handlers/http/handler.go \
	internal/service/service.go \
	internal/repository/repository.go \
	internal/models/models.go \
	internal/middleware/middleware.go \
	internal/proto/main_protos.proto \
	migrations/001_init.sql \
	scripts/seed.sql \
	api/openapi.yaml \
	Dockerfile \
	docker-compose.yml \
	README.md \
	.gitignore

	@echo "✅ $(SERVICE_NAME) structure created"

tree:
	@tree || echo "📦 install tree to visualize structure"

clean:
	rm -rf cmd internal migrations scripts api Dockerfile docker-compose.yml README.md .gitignore

protogen:
	@if [ -z "$(PROTO_DIR)" ]; then \
		echo "Usage: make protogen PROTO_DIR=<proto_directory>"; \
		exit 1; \
	fi
	cd $(PROTO_DIR) && \
	protoc --go_out=$(shell realpath $(PROTO_DIR)) --go-grpc_out=$(shell realpath $(PROTO_DIR)) --plugin=protoc-gen-go=$(shell go env GOPATH)/bin/protoc-gen-go --plugin=protoc-gen-go-grpc=$(shell go env GOPATH)/bin/protoc-gen-go-grpc --experimental_allow_proto3_optional *.proto && \
	go mod tidy

setupGrpc:
	wget -O protoc.zip https://github.com/protocolbuffers/protobuf/releases/download/v25.1/protoc-25.1-linux-x86_64.zip && \
	sudo apt install -y unzip && \
	unzip -o protoc.zip -d /tmp/protoc && \
	sudo rm -rf /usr/local/include/google && \
	sudo mv -f /tmp/protoc/bin/protoc /usr/local/bin/ && \
	sudo mv -f /tmp/protoc/include/* /usr/local/include/ && \
	rm protoc.zip && \
	rm -rf /tmp/protoc
	go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.35.2
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
