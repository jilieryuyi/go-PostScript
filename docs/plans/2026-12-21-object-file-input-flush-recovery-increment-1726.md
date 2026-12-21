# Increment 1726 — Input Flush recovery after Reader errors

## Scope
Audit Reader data-plus-error delivery, pushback ordering, stable EOF, no-progress behavior, and input Flush recovery.

## Findings
- Existing Read regression coverage exercises delayed data-plus-error delivery, pushback before deferred errors, invalidated UnreadByte eligibility, repeated pushback, and stable EOF.
- Input Flush returns a transient Reader error without closing the file. The retry path should continue consuming the same Reader after it recovers.

## Changes
- Added a regression using a scripted Reader that first returns a temporary error, then remaining bytes, then EOF.
- Verify the first Flush reports the original error, the file stays open, the second Flush drains all remaining data, and subsequent Read returns EOF.
- Reused object/object_test.go; no production code change and no new test file.

## Acceptance
- [x] Audit existing delayed Reader error and pushback coverage.
- [x] Audit stable EOF and no-progress coverage.
- [x] Add retry coverage for transient input Flush failure.
- [ ] gofmt and focused/full tests, race, configured fuzz, Vet, Lexer/Parser acceptance.
- [ ] Hosted CI reconciliation and fixes if needed.

## Status
Regression test committed to main; execution and CI pending.
