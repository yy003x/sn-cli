PREFIX ?= $(HOME)/.local
VERSION ?= 0.2.0-dev

.PHONY: build test check fmt install release
build:
	go build -trimpath -ldflags '-X github.com/yy003x/sn-cli/internal/infrastructure/buildinfo.Version=$(VERSION)' -o build/sn-cli ./cmd/sn-cli
test:
	go test ./...
check:
	test -z "$$(gofmt -l cmd internal)"
	bash -n bin/commit
	go vet ./...
	go test -race ./...
fmt:
	gofmt -w cmd internal
install: build
	PREFIX='$(PREFIX)' sh scripts/install.sh
release:
	VERSION='$(VERSION)' sh scripts/release.sh
