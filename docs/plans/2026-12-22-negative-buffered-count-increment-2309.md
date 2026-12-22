# Increment 2309 — Reject negative Buffered counts during File.Flush

## Scope
Validate the optional buffered-reader metadata before using it to decide whether to call Discard.

## Findings
- Increment 2308 validated the result of Discard, but `Buffered()` was still trusted without checking its count.
- A negative Buffered count was silently treated as zero, allowing Flush to proceed into the underlying read loop instead of rejecting a broken optional-reader contract.

## Changes
- [x] Reject negative Buffered counts with a descriptive error before Discard or further reads.
- [x] Add a negative-count test double in the existing `object/object_test.go`.
- [x] Verify Flush does not call Discard, does not mark EOF, and preserves queued pushback after the invalid metadata.
- [x] Keep Object regressions grouped in the existing test file; no new test file.
- [ ] Run focused Flush/discard tests and `go test ./object -count=1`.
- [ ] Run `go test ./... -count=1 -v -timeout 10s`.
- [x] Ignore CI results per project instruction.

## Validation
- Source and regression edits: complete.
- Runtime Go tests: pending local execution; GitHub file editing is not a Go execution environment.

## Commits
- Production: `5f1a0ecb18ed80b892959edc1f7151dd1d97d466`.
- Regression: `f05472cfb9303acb4e05494a0b6714405a59e7d5`.
