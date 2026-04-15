GO=go

SOURCE_DIR=./cmd/main.go
DEST_NAME=./bin/main

PROTO_SOURCE_DIR=./api/proto
PROTO_DEST_DIR=./api/gen

PROTO_FILES := $(shell find ${PROTO_SOURCE_DIR} -name "*.proto")

LOCAL_BIN := $(CURDIR)/bin

PROTOC_VERSION := 29.2
LOCAL_PROTOC_VERSION := $(shell protoc --version 2>/dev/null | grep -oE '[0-9]+(\.[0-9]+)+')
PROTOC_ZIP := protoc-$(PROTOC_VERSION)-linux-x86_64.zip
PROTOC_URL := https://github.com/protocolbuffers/protobuf/releases/download/v$(PROTOC_VERSION)/$(PROTOC_ZIP)

build:
	${GO} build -o ${DEST_NAME} ${SOURCE_DIR}

run:
	${DEST_NAME}

start: build run

docker-start:
	docker compose up --build

docker-clean:
	docker compose down --volumes && docker image prune -a -f

bin-deps:
	mkdir -p bin
	curl -sSL $(PROTOC_URL) -o /tmp/$(PROTOC_ZIP)
	unzip -o /tmp/$(PROTOC_ZIP) -d /tmp/protoc
	chmod u+w /tmp/protoc/bin/protoc
	cp /tmp/protoc/bin/protoc $(LOCAL_BIN)/
	cp -r /tmp/protoc/include $(LOCAL_BIN)/include
	rm -rf /tmp/$(PROTOC_ZIP) /tmp/protoc
	GOBIN=$(LOCAL_BIN) go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	GOBIN=$(LOCAL_BIN) go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	GOBIN=$(LOCAL_BIN) go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
	GOBIN=$(LOCAL_BIN) go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@latest

proto-version-check:
	@if [ "$(LOCAL_PROTOC_VERSION)" != "$(PROTOC_VERSION)" ]; then \
		echo "Wrong protoc version: found $(LOCAL_PROTOC_VERSION), expected $(PROTOC_VERSION)"; \
		exit 1; \
	fi

proto-gen:
	PATH=:$(LOCAL_BIN):$$PATH protoc -I ${PROTO_SOURCE_DIR} \
	--go_out=${PROTO_DEST_DIR} --go_opt=paths=source_relative \
	--go_opt=Musers/users.proto=agrodrone/api/gen/users \
	--go-grpc_out=${PROTO_DEST_DIR} --go-grpc_opt=paths=source_relative \
	--grpc-gateway_out=${PROTO_DEST_DIR} --grpc-gateway_opt=paths=source_relative \
	--openapiv2_out=./swagger \
	--openapiv2_opt=logtostderr=true \
	--openapiv2_opt=allow_merge=true \
	--openapiv2_opt=merge_file_name=api \
	${PROTO_FILES}

clean:
	rm -f ${DEST_NAME}

.PHONY: gen proto-gen
