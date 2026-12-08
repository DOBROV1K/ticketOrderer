#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
if [ -n "${PROTOC_INCLUDE:-}" ]; then
    set -- "-I$PROTOC_INCLUDE"
else
    set --
fi

protoc -I api "$@" --go_out=. --go_opt=module=ticketOrderer \
  --go-grpc_out=. --go-grpc_opt=module=ticketOrderer \
  --grpc-gateway_out=. --grpc-gateway_opt=module=ticketOrderer \
  --openapiv2_out="$tmp" --openapiv2_opt=json_names_for_fields=false \
  catalog_api/catalog.proto booking_api/booking.proto ticket_api/ticket.proto
python3 scripts/merge-swagger.py "$tmp" api/swagger/swagger.json
