# Increment 721 — Repeated composite failure isolation

Date: 2026-12-19
Branch: main
Status: Implemented and archived; execution validation pending

## Audit findings
The existing sequential failure fuzz target covers a valid composite followed by one failing composite and Parse's cached-error behavior. Increment 720 covers one caller-directed skip and recovery. The missing deterministic case is repeated direct `parseObject` failures, with successful composites between them, on the same Parser.

## Work
- [x] Add a single deterministic test interleaving successful Array/Procedure/Dictionary parses with two malformed composites.
- [x] Verify each failure returns no partial Node, preserves the failed opener cursor, and restores depth to zero.
- [x] Explicitly skip each malformed range and verify subsequent valid composites parse correctly.
- [x] Verify the final cursor reaches EOF and state remains clean.
- [x] Keep coverage in `parser/parser_test.go`; no production change or new test file.
- [x] Update incremental plan, status, and development log.
- [ ] gofmt, focused test, `go test ./parser`, `go test ./...`, race, and vet are not executed; no pass is claimed.

## Constraints
Continue on `main`; do not conflate direct low-level parser recovery with top-level `Parse()`, which intentionally caches its first result/error.
