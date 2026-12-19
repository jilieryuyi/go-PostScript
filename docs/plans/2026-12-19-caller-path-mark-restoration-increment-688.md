# Increment 688 — Caller path-mark restoration across shared BOS traversal

Date: 2026-12-19
Branch: main
Status: Planned

## Objective
Exercise the parser's cycle-detection path map when caller-owned entries overlap actual BOS object indexes. Existing fuzz cases use unrelated sentinel indexes; this batch verifies both pre-existing false marks and an unrelated true mark survive success, depth failure, and retry.

## Planned work
- [ ] Add bounded `FuzzBinaryObjectNodeCallerPathMarkRestoration` to the existing `parser/parser_test.go`.
- [ ] Cover overlapping caller marks for root and nested array indexes, plus an unrelated true sentinel.
- [ ] Exercise depth-failure followed by successful retry using the same path map.
- [ ] Assert exact restoration of caller map entries and AST values/source positions.
- [ ] Keep all tests grouped in `parser/parser_test.go`; do not create a new test file.
- [ ] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and the incremental archive with completion state.
- [ ] Record test/CI status honestly; no pass may be claimed without an executed test result.

## Validation
- Intended: `gofmt -w parser/parser_test.go`, `go test ./parser`, `go test ./...`, and focused fuzzing.
- Environment limitation: GitHub file operations do not execute Go; prior CI runs frequently failed without job-step/log details. Such CI failures do not block this independent test-coverage increment.
