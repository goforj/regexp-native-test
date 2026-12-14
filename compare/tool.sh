#!/usr/bin/env bash
set -eu
case "$1" in
    */link) shift; exec "$BENCH_LINKER" "$@" ;;
    *) exec "$@" ;;
esac
