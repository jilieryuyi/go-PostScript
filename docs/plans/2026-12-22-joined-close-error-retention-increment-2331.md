# Increment 2331 — Joined Close error retention

## Goal
Verify a combined Flush and endpoint Close failure remains observable through CloseError, including after repeated Close calls.

## Scope
- Extend the existing shared-endpoint joined-error test in object/object_test.go.
- Assert CloseError contains both original causes immediately after the first failed Close.
- Assert the same causes remain available after repeated Close returns nil.
- Keep the change in the existing object test file; no production change or new test file.

## Acceptance
- [x] Verify Close returns an error matching both Flush and Close causes.
- [x] Verify CloseError exposes both causes after the first Close.
- [x] Verify repeated Close remains a no-op and does not retry endpoint operations.
- [x] Verify CloseError retains both original causes after repeated Close.
- [ ] Run focused shared endpoint close tests, go test ./object -count=1, and go test ./... -count=1 -v -timeout 10s locally; ignore CI.

## Status
Regression assertions added and statically reviewed. Local Go runtime validation pending.

## Implementation
- Test change: e89a7e5ec6869a4ac75e2a5616562b82a045f757.
