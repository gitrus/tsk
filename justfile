set dotenv-load
set dotenv-filename := ".env.local"
export GOTOOLCHAIN := "local"

default:
    @just --list

fmt:
    golangci-lint fmt

lint:
    go mod tidy -diff
    golangci-lint run ./...

build:
    go build -trimpath -o build/tsk .

unit:
    go test -race ./...

test: unit

check: lint build test smoke

smoke: build
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p tmp
    data=$(mktemp -d "$PWD/tmp/smoke.XXXXXXXX")
    export XDG_DATA_HOME="$data"
    build/tsk new 'smoke task' >/dev/null
    build/tsk ls -f json | jq -e 'length == 1 and .[0].title == "smoke task" and .[0].id == 1'
    rm "$data/tsk/bolt.db"
    rmdir "$data/tsk" "$data"
