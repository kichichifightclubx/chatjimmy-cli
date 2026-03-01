.PHONY: build install clean version test

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -s -w -X main.Version=$(VERSION)

build:
	go build -ldflags "$(LDFLAGS)" -o chatjimmy ./cmd/chatjimmy

install: build
	go install -ldflags "$(LDFLAGS)" ./cmd/chatjimmy

clean:
	rm -f chatjimmy

version:
	@echo $(VERSION)

test:
	go test ./...

# Cross-platform builds (manual)
build-all:
	GOOS=darwin GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o chatjimmy-darwin-arm64 ./cmd/chatjimmy
	GOOS=darwin GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o chatjimmy-darwin-amd64 ./cmd/chatjimmy
	GOOS=linux GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o chatjimmy-linux-amd64 ./cmd/chatjimmy
	GOOS=windows GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o chatjimmy-windows-amd64.exe ./cmd/chatjimmy
