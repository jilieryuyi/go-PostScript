#!/bin/sh
# Run the six Tier-1 mutation campaigns sequentially on one immutable main revision.
# Run from any directory; output includes reproducibility metadata and per-target timing.

set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
cd "$ROOT"

if ! command -v git >/dev/null 2>&1; then
    printf '%s\n' 'ERROR: git is required to identify the tested revision.' >&2
    exit 1
fi
if ! command -v go >/dev/null 2>&1; then
    printf '%s\n' 'ERROR: Go is required to run mutation fuzz campaigns.' >&2
    exit 1
fi

branch=$(git branch --show-current)
if [ "$branch" != "main" ]; then
    printf 'ERROR: expected branch main, got %s\n' "$branch" >&2
    exit 1
fi
if [ -n "$(git status --porcelain)" ]; then
    printf '%s\n' 'ERROR: working tree must be clean so all campaigns test one exact revision.' >&2
    git status --short >&2
    exit 1
fi

revision=$(git rev-parse HEAD)

check_target() {
    package=$1
    target=$2
    listing=$(go test "./$package" -list "^$target$")
    if ! printf '%s\n' "$listing" | grep -F -x "$target" >/dev/null; then
        printf 'ERROR: fuzz target %s was not discovered in package %s.\n' "$target" "$package" >&2
        exit 1
    fi
}

# Discover every target before spending time on any mutation campaign.
check_target lexer FuzzLexerArbitraryByteInputDoesNotPanic
check_target lexer FuzzLexerBinaryTokenTruncationAndBounds
check_target lexer FuzzDecodeBinaryObjectSequenceBounds
check_target parser FuzzParserArbitraryTokenStreams
check_target parser FuzzParserSharedCyclicBOSRootsAcrossTokens
check_target parser FuzzParseSourcePublicAPIParity
printf '%s\n' '== Tier-1 mutation fuzz campaign metadata =='
printf 'commit: %s\n' "$revision"
printf 'branch: %s\n' "$branch"
printf 'go: %s\n' "$(go version)"
printf 'GOOS/GOARCH: %s/%s\n' "$(go env GOOS)" "$(go env GOARCH)"
printf 'campaigns: 6; fuzztime: 30s each; parallel: 1; order: sequential\n'
printf 'campaign_start_utc: %s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)"

run_campaign() {
    package=$1
    target=$2
    started=$(date +%s)
    printf '\n== %s / %s ==\n' "$package" "$target"
    printf 'started_utc: %s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
    go test "./$package" -run='^$' -fuzz="^$target$" -fuzztime=30s -parallel=1
    finished=$(date +%s)
    printf 'elapsed_seconds: %s\n' "$((finished - started))"
    printf 'finished_utc: %s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
    current_branch=$(git branch --show-current)
    if [ "$current_branch" != "main" ]; then
        printf 'ERROR: branch changed during campaign sequence (main -> %s).\n' "$current_branch" >&2
        exit 1
    fi
    current_revision=$(git rev-parse HEAD)
    if [ "$current_revision" != "$revision" ]; then
        printf 'ERROR: HEAD changed during campaign sequence (%s -> %s).\n' "$revision" "$current_revision" >&2
        exit 1
    fi
    if ! git diff --quiet || ! git diff --cached --quiet; then
        printf '%s\n' 'ERROR: tracked files changed during fuzz campaign; refusing to run later targets.' >&2
        git status --short >&2
        exit 1
    fi
    untracked=$(git ls-files --others --exclude-standard)
    for path in $untracked; do
        case "$path" in
            lexer/testdata/fuzz/*|parser/testdata/fuzz/*)
                ;;
            *)
                printf 'ERROR: unexpected untracked file created during fuzz campaign: %s\n' "$path" >&2
                git status --short >&2
                exit 1
                ;;
        esac
    done
    if [ -n "$untracked" ]; then
        printf '%s\n' 'Preserved newly discovered fuzz corpus:'
        printf '%s\n' "$untracked"
    fi
}

run_campaign lexer FuzzLexerArbitraryByteInputDoesNotPanic
run_campaign lexer FuzzLexerBinaryTokenTruncationAndBounds
run_campaign lexer FuzzDecodeBinaryObjectSequenceBounds
run_campaign parser FuzzParserArbitraryTokenStreams
run_campaign parser FuzzParserSharedCyclicBOSRootsAcrossTokens
run_campaign parser FuzzParseSourcePublicAPIParity

printf '\n%s\n' 'All six Tier-1 mutation fuzz campaigns completed successfully.'
untracked=$(git ls-files --others --exclude-standard)
if [ -n "$untracked" ]; then
    printf '%s\n' 'Preserved fuzz corpus files:'
    printf '%s\n' "$untracked"
fi
printf 'tested_commit: %s\n' "$revision"
printf 'campaign_finished_utc: %s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
