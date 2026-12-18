# BOS exhaustive array-reference range matrix — Increment 227

## Goal

Add a compact exhaustive boundary matrix for array-reference start/length combinations against a fixed object-record region, across all four BOS encodings.

## Audit findings

- Existing tests already cover empty references, maximum uint16 lengths, large and unaligned offsets, nested/self/mutual cycles, exact-end ranges, overlap, and ranges crossing into string data.
- The remaining useful gap is a systematic Cartesian matrix checking every small start/length pair against the same known record count. This catches off-by-one errors at both the start and exclusive end boundary without adding a separate test file.

## Checklist

- [x] Inspect array-reference decoder and existing boundary tests.
- [x] Archive plan before implementation.
- [ ] Add exhaustive start/length matrix for offsets before, at, within, and beyond the record region.
- [ ] Run the matrix across token types 128–131 and assert accepted references or precise bounds errors.
- [ ] Keep tests in `lexer/lexer_test.go`; no new test file.
- [ ] Update coverage and development records.
- [ ] Inspect CI diagnostics; CI failure does not block the next increment.
- [ ] State local test/coverage status accurately.

## Acceptance

For a five-record region, every non-empty reference is accepted exactly when its half-open range lies within the record region; empty references retain their defined ignored-value behavior. All four BOS encodings behave consistently.
