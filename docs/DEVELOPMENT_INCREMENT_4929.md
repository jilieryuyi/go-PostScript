# Increment 4929 — reject truncated inline-image payloads

## Baseline
The user reported `go test ./... -json -timeout=300s` passing on parent `main` revision `5b27951959d48010f1bf2c8a43e86d57bd92a69b`. This report predates the current changes.

## Problem
After a valid inline-image `ID` separator, the scanner searched for a properly bounded `EI` marker. If none existed before EOF, it returned success with the end of the input. Context-aware callers therefore could not distinguish a complete inline image from a truncated payload.

## Changes
- Return an `ErrInvalidOptions`-wrapped error when the payload scan reaches EOF without a valid `EI`.
- Add a context-aware regression test for a truncated payload, asserting an error and no exposed tokens.
- Keep the existing token wrapper's fail-closed behavior.

## Validation
- Source and regression test committed to remote `main`.
- User-reported full-suite pass is a parent-revision baseline only.
- Required on this exact revision: gofmt, focused inline-image tests, `go test ./... -json -timeout=300s`, and `go vet ./...`.
- **Status: IMPLEMENTED / SOURCE REVIEWED / VALIDATION PENDING.**

## Next
Validate this increment, then inspect remaining inline-image dictionary termination and boundary conditions, especially malformed `ID` separators and EOF behavior.
