#!/bin/sh
set -eu
cd "$(dirname "$0")/.."

project="ticketorderer-test-$$"
export POSTGRES_PORT="${POSTGRES_PORT:-56432}"
export REDIS_PORT="${REDIS_PORT:-56479}"
export KAFKA_PORT="${KAFKA_PORT:-59192}"

cleanup() {
    docker compose -p "$project" down -v
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
docker compose -p "$project" up -d db-init redis kafka-init
docker compose -p "$project" wait db-init kafka-init

packages=$(go list ./... | awk '$0 !~ /\/internal\/pb\// {print}' | paste -sd ',' -)
TICKETORDERER_INTEGRATION=1 go test -count=1 -covermode=atomic -coverpkg="$packages" -coverprofile=coverage.out ./...
go tool cover -func=coverage.out | awk '/^total:/ {print; value=$3; sub(/%/, "", value); if (value+0 < 70) exit 1}'
