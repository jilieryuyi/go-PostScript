# Increment 201 — BOS shared string payload and empty-string offset semantics

## Goal

Lock down string payload sharing and empty-string handling without assuming undocumented restrictions on overlapping non-empty ranges.

## Scope

- Add one table-driven test to existing `lexer/lexer_test.go` for token types 128–131.
- Verify two String records may share the same valid payload range and decode to equal string values.
- Verify an empty String ignores a maximal uint32 value/offset while a neighboring non-empty String decodes normally.
- Verify the shared payload begins exactly after the complete object-record region and the BOS token ends at the declared total size.
- Verify malformed empty/non-empty mixtures retain the BOS error position and extended-header cursor when an actual malformed non-empty string offset is present.
- No production changes unless a concrete defect is demonstrated; do not assert partial-overlap policy without format evidence.

## Checklist

- [x] Add focused shared/empty string tests for four encodings.
- [ ] Run gofmt and focused test if Go execution is available.
- [ ] Run `go test ./...`; record actual output or environment limitation.
- [x] Update development plan, status, and log.
- [x] Record CI evidence; infrastructure failure does not block progress.
- [ ] Commit all increment artifacts on `main`.

## Completion criteria

Shared valid string ranges and empty strings with ignored offsets decode as expected; malformed non-empty offsets fail without consuming payload beyond the extended header. No test pass is claimed without actual Go command output.


## CI evidence

- Go CI Run `50317319328` (#1752), Job `155210692657`, and Runner Diagnostic Run `50317319521` (#1366), Job `155210692975`, completed as failure with empty step lists.
- No Go command output is available. Formatting and test execution remain unverified; no pass is claimed.
