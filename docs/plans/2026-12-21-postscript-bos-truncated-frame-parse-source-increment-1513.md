# Increment 1513 — BOS truncated-frame rejection through ParseSource

## Goal
Audit and strengthen the public `ParseSource` contract for malformed/truncated Binary Object Sequence (BOS) frames. Malformed binary input must return a positioned `*lexer.LexError` and never expose a partial `Program`.

## Scope
- Map normal and extended header truncation points to existing Lexer and ParseSource tests.
- Audit record-count versus available-record bytes, subsidiary character-data boundaries, and truncated name/string payloads.
- Exercise BOS token variants 128–131 and enclosing source contexts where meaningful.
- Assert stable diagnostic category, BOS introducer position, and atomic ParseSource failure.
- Reuse helpers and consolidate cases in `parser/parser_test.go`; keep Lexer framing tests in `lexer/lexer_test.go`. Add no feature-specific test file.
- Change production code only for a reproducible PLRM-backed defect.

## Acceptance criteria
- [ ] Existing coverage inventory completed; no duplicate cases added.
- [ ] Confirmed gaps covered by table-driven tests in existing module test files.
- [ ] `gofmt` clean and `go test ./...` passes.
- [ ] Lexer and Parser statement coverage each remain 100.0%.
- [ ] `go test -race ./...`, all three configured fuzz targets, and `go vet ./...` pass.
- [ ] Hosted CI passes on the exact final source SHA.

## Sequencing / CI gate
- Increment 1512 source SHA: `8124af61cddc144d61b820164cb4a9a7f6bc0847`; style-only HEAD at plan creation: `ab5837365df04e877cb5904633f5d1a5182d9bc1`.
- CI #3795 was interrupted during Go setup; formatting/tests were skipped, so it is not an acceptance run.
- CI #3796 targets the style-only HEAD. Do not push source changes until it reaches a terminal state and its exact SHA is reconciled.
- If #3796 does not execute, diagnose/retry hosted CI before the next source push.

## Status
PLANNED. No implementation or test result is claimed yet.
