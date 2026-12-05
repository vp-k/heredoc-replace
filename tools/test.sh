#!/bin/sh
sh "$(dirname "$0")/cpucheck.sh" || exit 1
export GOMAXPROCS=1 GOTOOLCHAIN=local
go test -p 1 -parallel 1 ./...
