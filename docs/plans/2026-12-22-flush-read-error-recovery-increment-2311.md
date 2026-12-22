# Increment 2311 — Flush recovery after data-bearing read errors

## Scope
Verify input Flush behavior when the underlying Reader returns both data and a non-EOF error.

## Audit
- Flush intentionally discards bytes read while draining input.
- A non-EOF error returned with data must still be surfaced to the caller.
- Wrapper pushback must remain intact on the failed Flush; after the caller consumes it, a later Flush must be able to resume and establish EOF.
- The current implementation follows this behavior; no production change was justified.

## Changes
- [x] Add a scripted sequence-reader regression in existing `object/object_test.go`.
- [x] Verify data-plus-error is returned as the Flush error.
- [x] Verify pushback survives the failed Flush and remains readable.
- [x] Verify a subsequent Flush resumes and establishes stable EOF.
- [x] Keep tests grouped in the existing Object test file; no new test file.
- [ ] Run focused Flush tests and `go test ./object -count=1`.
- [ ] Run `go test ./... -count=1 -v -timeout 10s`.
- [x] Ignore CI results per project instruction.

## Validation
- Regression source authored; runtime Go tests pending local execution.
- No production code changed in this increment.

## Commit
- Test: `f639aa20a5d69bded48c9e076fe7020c598f397a`.
