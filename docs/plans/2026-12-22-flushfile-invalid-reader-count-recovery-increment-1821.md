# Increment 1821 — Flush invalid Reader count recovery

## Goal
Exercise the `File.Flush` drain guard for Readers that violate the `io.Reader` contract by returning a negative count or a count larger than the supplied buffer. Confirm the invalid result is rejected without corrupting wrapper pushback, and a later valid retry can finish draining.

## Scope
- Add one small scripted Reader and table-driven subtests in the existing `object/object_test.go` Flush coverage.
- For each invalid count, first read and push back a valid byte, then make Flush encounter the invalid count.
- Assert an error, preserved pushback, open/non-EOF state, and successful retry after the Reader resumes with data then EOF.
- Keep tests grouped in the existing object test file; no production change unless the regression demonstrates one.
- Validate with gofmt, focused/full tests, race, configured fuzz, vet, coverage, and hosted CI.

## Progress
- [x] Add `TestFileFlushRejectsInvalidReaderCountsAndRecovers` with negative-count and oversized-count subtests in `object/object_test.go`; verify invalid counts are rejected, pushback survives, and retry drains to EOF.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, vet, and coverage gates.
- [ ] Inspect and remediate hosted CI results.

Status: regression coverage committed in `924fd51`; validation pending.
