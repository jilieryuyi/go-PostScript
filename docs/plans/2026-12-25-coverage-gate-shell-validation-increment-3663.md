# Increment 3663 — coverage gate shell and diagnostic parser validation

## Scope
Validate the existing `coverage.sh` shell syntax and the Increment 3660/3661 coverprofile block-range diagnostic without claiming package coverage.

## Checks performed
- Reconstructed the current `coverage.sh` contents from `main` and ran `sh -n`: passed.
- Exercised the exact AWK source-range extraction logic against representative Go coverprofile records:
  - `example.com/p/lexer.go:12.3,15.7 2 0` → `example.com/p/lexer.go:12-15`
  - covered records are omitted;
  - `example.com/p/parser.go:101.2,103.4 1 0` → `example.com/p/parser.go:101-103`.
- The literal-dot split correctly preserves line and column boundaries and emits only zero-count blocks.

## Validation boundary
- User reported `go test ./... -json -timeout=300s` passed on the preceding main revision; accepted without rerunning.
- This environment does not have the repository checkout / Go package execution context, so `./coverage.sh` was not run against the actual packages.
- Lexer and Parser 100.0% statement coverage remains unverified until `./coverage.sh` completes on current main.
- CI results are ignored.

## Status
**SHELL SYNTAX VERIFIED / DIAGNOSTIC PARSER VERIFIED / PACKAGE COVERAGE PENDING / 85%.**
