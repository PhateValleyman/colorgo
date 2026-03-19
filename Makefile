GO      = go
STRIP   = strip
PROG    = co-go
OUT     = ./bin/

PREFIX ?= /data/data/com.termux/files/usr

all:

redmi:
	CGO_ENABLED=1 GOOS=android GOARCH=arm64 $(GO) build -trimpath -v -x -o $(OUT)/$(PROG)-redmi
	$(STRIP) $(OUT)/$(PROG)-redmi

server:
	CGO_ENABLED=1 GOOS=linux GOARCH=arm GOARM=5 $(GO) build -trimpath -v -x -o $(OUT)/$(PROG)-server
	$(STRIP) $(OUT)/$(PROG)-server

native:
	$(GO) build -trimpath -v -x -o $(OUT)/$(PROG)
	$(STRIP) $(OUT)/$(PROG)

uninstall:
	rm -f $(OUT)/$(PROG)
	rm -f $(PREFIX)/bin/$(PROG)

.PHONY: all redmi server native uninstall
