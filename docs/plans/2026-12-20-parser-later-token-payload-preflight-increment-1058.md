# Increment 1058 — later-token payload validation before Resolver callbacks

## Objective
Prove that the Parser validates the complete token snapshot before invoking a caller-provided system-name Resolver. A malformed payload in a later token must not allow an earlier encoded name to trigger a callback.

## Scope
- Extend the existing consolidated `parser/parser_test.go`; do not create a new test file.
- Cover malformed scalar, structural, and homogeneous-number-array payloads after a valid encoded-name token.
- Assert exact syntax diagnostics, zero Resolver calls, unchanged Parser cursor/depth, and cached failure identity.
- No production change unless the regression exposes a real defect.

## Acceptance criteria
- [ ] Table-driven test covers malformed later integer, structural delimiter, and homogeneous-number-array payloads.
- [ ] Resolver is never invoked before complete token payload preflight succeeds.
- [ ] Parser state and cached failure remain stable.
- [ ] gofmt, focused/full tests, race, fuzz, vet, and coverage are checked where execution is available; unexecuted checks remain explicitly pending.
- [ ] CI run and job allocation/logs are inspected and recorded.
- [ ] Development plan, status, and log are incrementally archived.

## Test organization
Keep all Parser tests in `parser/parser_test.go`, adjacent to existing Parse preflight and Resolver side-effect tests. No new test file.
