GO ?= go
PROG ?= colorgo
OUT ?= ./bin
PREFIX ?= /data/data/com.termux/files/usr

BUILD_FLAGS ?= -v -x -mod=vendor -trimpath
LINK_FLAGS ?= -s -w

all: test native

test:
	CGO_ENABLED=0 $(GO) test $(BUILD_FLAGS) ./...

native:
	mkdir -p "$(OUT)"
	CGO_ENABLED=0 $(GO) build $(BUILD_FLAGS) -ldflags "$(LINK_FLAGS)" -o "$(OUT)/$(PROG)" .

redmi:
	mkdir -p "$(OUT)"
	CGO_ENABLED=0 GOOS=android GOARCH=arm64 $(GO) build $(BUILD_FLAGS) -ldflags "$(LINK_FLAGS)" -o "$(OUT)/$(PROG)-redmi" .

server:
	mkdir -p "$(OUT)"
	CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=5 $(GO) build $(BUILD_FLAGS) -ldflags "$(LINK_FLAGS)" -o "$(OUT)/$(PROG)-server" .

uninstall:
	rm -f "$(OUT)/$(PROG)"
	rm -f "$(PREFIX)/bin/$(PROG)"

.PHONY: all test native redmi server uninstall
