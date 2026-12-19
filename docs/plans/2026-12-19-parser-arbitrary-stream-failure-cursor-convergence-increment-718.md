# Increment 718 — arbitrary token stream failure cursor convergence

Date: 2026-12-19
Branch: main
Status: Completed — test change and archive committed; execution validation pending

## Objective
Strengthen the existing arbitrary-token-stream parser fuzz target so failed parses prove that composite depth is fully unwound and the cursor remains at a valid unconsumed token identifying the failure point.

## Audit
- The target already checks successful full-token consumption, successful and failed Parse cache identity, and depth restoration.
- Failure cases did not assert cursor validity or that the parser remained positioned on the token where parsing stopped.
- The fuzzer always appends EOF, so a failed parse should retain a current non-EOF token (including a token after an unexpected early EOF).

## Work
- [x] Reuse `FuzzParserArbitraryTokenStreams` in `parser/parser_test.go`.
- [x] On every failed Parse, assert composite depth returns to zero.
- [x] Assert the cursor remains within the token snapshot and current token is non-EOF.
- [x] Keep tests in the existing parser module test file; no new test file and no production changes.
- [x] Update incremental plan, status, and development log.
- [ ] gofmt, focused fuzz, `go test ./parser`, `go test ./...`, race, and vet have not been executed; no pass is claimed.

## Constraints
- Continue directly on `main`.
- Group related parser tests in `parser/parser_test.go`; avoid test-file proliferation.
- CI failures are recorded independently and do not block further implementation.
