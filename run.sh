#!/usr/bin/env bash
set -e

if [[ ${1-} == "-g" ]]; then
    shift
    AOC_DEBUG=1 dlv debug main.go -- "$@"
else
    go run main.go "$@"
fi