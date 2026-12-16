SHELL := /bin/bash

PROTO_SRC := $(shell find proto services -path '*/api/v1/*.proto' -type f 2>/dev/null | sort)
PROTO_OUT_GO := api/v1/gen/go
PROTO_OUT_TS := api/v1/gen/ts
PROTO_OUT_SWIFT := mobile/ios

.PHONY: help proto proto-go proto-ts proto-swift proto-check work-sync clean-generated common-test

help:
	@echo "Targets:"
	@echo "  proto        Generate Go, TypeScript, and Swift clients"
	@echo "  proto-go     Generate Go protobuf and gRPC clients"
	@echo "  proto-ts     Generate TypeScript protobuf clients"
	@echo "  proto-swift  Generate Swift protobuf clients"
	@echo "  proto-check  Validate all proto source files"
	@echo "  work-sync    Synchronize go.work modules"
	@echo "  common-test  Test the shared common module"

proto: proto-check proto-go proto-ts proto-swift

proto-check:
	@command -v protoc >/dev/null || { echo "protoc is required"; exit 1; }
	@set -e; for proto in $(PROTO_SRC); do \
		protoc -I . -I proto --descriptor_set_out=/dev/null --include_imports $$proto || exit 1; \
	done

proto-go:
	@command -v protoc-gen-go >/dev/null || { echo "protoc-gen-go is required"; exit 1; }
	@command -v protoc-gen-go-grpc >/dev/null || { echo "protoc-gen-go-grpc is required"; exit 1; }
	@set -e; for proto in $(PROTO_SRC); do \
		case "$$proto" in \
			services/*/api/v1/*.proto) \
				service=$$(echo "$$proto" | cut -d/ -f2); \
				out="services/$$service/$(PROTO_OUT_GO)"; \
				mkdir -p "$$out"; \
				protoc -I "services/$$service/api/v1" -I proto --go_out="$${out}" --go_opt=paths=source_relative \
					--go-grpc_out="$${out}" --go-grpc_opt=paths=source_relative "$$(basename "$$proto")";; \
			proto/v1/*.proto) \
				mkdir -p "$(PROTO_OUT_GO)"; \
				protoc -I . -I proto --go_out=. --go_opt=paths=source_relative \
					--go-grpc_out=. --go-grpc_opt=paths=source_relative "$$proto";; \
		esac; \
	done

proto-ts:
	@command -v protoc-gen-es >/dev/null || { echo "protoc-gen-es is required (npm i -g @bufbuild/protoc-gen-es)"; exit 1; }
	@set -e; for proto in $(PROTO_SRC); do \
		case "$$proto" in \
			services/*/api/v1/*.proto) \
				service=$$(echo "$$proto" | cut -d/ -f2); \
				out="services/$$service/$(PROTO_OUT_TS)"; \
				mkdir -p "$$out"; \
				protoc -I "services/$$service/api/v1" -I proto --es_out="$${out}" --es_opt=target=ts "$$(basename "$$proto")";; \
			proto/v1/*.proto) \
				mkdir -p "proto/ts"; \
				protoc -I . -I proto --es_out=proto/ts --es_opt=target=ts "$$proto";; \
		esac; \
	done

proto-swift:
	@command -v protoc-gen-swift >/dev/null || { echo "protoc-gen-swift is required"; exit 1; }
	@command -v protoc-gen-swiftgrpc >/dev/null || { echo "protoc-gen-swiftgrpc is required"; exit 1; }
	@set -e; for proto in $(PROTO_SRC); do \
		mkdir -p "$(PROTO_OUT_SWIFT)"; \
		protoc -I . -I proto --swift_out="$(PROTO_OUT_SWIFT)" --swift_opt=Visibility=Public \
			--swiftgrpc_out="$(PROTO_OUT_SWIFT)" --swiftgrpc_opt=Visibility=Public "$$proto"; \
	done

work-sync:
	go work sync

common-test:
	cd common && go test ./...

clean-generated:
	find services -path '*/api/v1/gen/go/*' -type f -delete
	find services -path '*/api/v1/gen/ts/*' -type f -delete
