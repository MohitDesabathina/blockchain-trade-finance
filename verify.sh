#!/bin/sh
set -eu
cd "$(dirname "$0")"
. ./tools.sh
. ./goenv.sh
export GOPROXY=off npm_config_offline=true
case "${1:-fast}" in fast|lite|full) ;; *) exit 2;; esac
go test -count=1 ./...
if [ "${1:-fast}" = fast ]; then exit 0; fi
go vet ./...
go build -o .runtime/quay ./cmd/server
node scripts/build.mjs
node scripts/browser.mjs
if [ "$1" = full ]; then node scripts/network.mjs; fi
