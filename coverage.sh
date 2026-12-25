#!/bin/sh
# Run the complete test suite and report independent package coverage.
# Coverage is informational during feature development; it is not a blocking gate.
# Set COVERAGE_OUTPUT_DIR to retain package profiles for follow-up analysis.

set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
cd "$ROOT"

if [ -n "${COVERAGE_OUTPUT_DIR:-}" ]; then
    profile_dir=$COVERAGE_OUTPUT_DIR
    mkdir -p "$profile_dir"
    printf 'Coverage profiles will be retained in: %s\n' "$profile_dir"
else
    # Keep temporary profiles relative to the repository. This avoids passing a
    # Cygwin/POSIX TMPDIR path through to the native Windows Go toolchain.
    profile_dir=$(mktemp -d ".go-postscript-coverage.XXXXXX")
    trap 'rm -rf "$profile_dir"' EXIT HUP INT TERM
fi

printf '%s\n' '== Full repository test suite =='
go test -count=1 ./...

report_package() {
    package=$1
    profile=$2

    printf '\n== Coverage: %s ==\n' "$package"
    go test -count=1 -coverprofile="$profile" "$package"

    coverage_output=$(go tool cover -func="$profile")
    report=$(printf '%s\n' "$coverage_output" | awk '/^total:/ { print; found = 1 } END { if (!found) exit 1 }')
    printf '%s\n' "$report"

    percentage=$(printf '%s\n' "$report" | awk '$1 == "total:" { print $NF }')
    if [ "$percentage" != "100.0%" ]; then
        printf 'INFO: %s statement coverage is %s; continue feature work and address gaps during coverage optimization.\n' "$package" "$percentage"
        printf '%s\n' 'Functions below 100.0%:'
        printf '%s\n' "$coverage_output" | awk '$1 != "total:" && $3 != "100.0%" { print }'
        printf '%s\n' 'Uncovered source blocks (file:start-end):'
        awk 'NR > 1 && $NF == 0 {
            split($1, location, ":")
            split(location[2], span, ",")
            split(span[1], first, "[.]")
            split(span[2], last, "[.]")
            printf "%s:%s-%s\n", location[1], first[1], last[1]
        }' "$profile"
    fi
}

report_package ./lexer "$profile_dir/lexer.cover"
report_package ./object "$profile_dir/object.cover"
report_package ./parser "$profile_dir/parser.cover"
report_package ./vm "$profile_dir/vm.cover"

printf '\n%s\n' 'All tests passed; coverage reports are informational and do not enforce a 100.0% gate.'
