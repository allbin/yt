# the release tag (v0.1.0), or tag-commits-gsha after it, or the short sha
# before any tag; -dirty when the working tree has uncommitted changes
version := `git describe --tags --always --dirty 2>/dev/null || echo unknown`
ldflags := "-X github.com/allbin/yt/internal/version.version=" + version

default:
    @just --list

build:
    go build -ldflags "{{ldflags}}" -o yt .

test:
    go test ./...

lint:
    golangci-lint run

check: lint test

docs:
    go run ./internal/tools/docgen -out ./docs/cli

install:
    go install -ldflags "{{ldflags}}" .
    yt install skill
    yt install completion
