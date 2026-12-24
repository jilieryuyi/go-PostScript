#!/bin/sh
# Run the complete test suite and enforce independent Lexer / Parser coverage.
# Coverage profiles are temporary and are removed on exit.

set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
cd "$ROOT"

tmp_dir=$(mktemp -d "${TMPDIR:-/tmp}/go-postscript-coverage.XXXXXX")
trap 'rm -rf "$tmp_dir"' EXIT HUP INT TERM

printf '%s\n' '== Full repository test suite =='
go test ./...

check_package() {
    package=$1
    profile=$2

    printf '\n== Coverage: %s ==\n' "$package"
    go test -coverprofile="$profile" "$package"

    coverage_output=$(go tool cover -func="$profile")
    report=$(printf '%s\n' "$coverage_output" | awk '/^total:/ { print; found = 1 } END { if (!found) exit 1 }')
    printf '%s\n' "$report"

    percentage=$(printf '%s\n' "$report" | awk '{ print $3 }')
    if [ "$percentage" != "100.0%" ]; then
        printf 'ERROR: %s statement coverage is %s; required 100.0%%\n' "$package" "$percentage" >&2
        printf '%s\n' 'Functions below 100.0%:' >&2
        printf '%s\n' "$coverage_output" | awk '$1 != "total:" && $3 != "100.0%" { print }' >&2
        return 1
    fi
}

check_package ./lexer "$tmp_dir/lexer.cover"
check_package ./parser "$tmp_dir/parser.cover"

printf '\n%s\n' 'All tests passed; Lexer and Parser statement coverage are both 100.0%.'
