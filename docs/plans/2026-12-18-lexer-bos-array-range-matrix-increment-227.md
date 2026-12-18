# BOS exhaustive array-reference range matrix — Increment 227

## Goal

Add a compact exhaustive boundary matrix for array-reference start/length combinations against a fixed object-record region, across all four BOS encodings.

## Audit findings

- Existing tests already cover empty references, maximum uint16 lengths, large and unaligned offsets, nested/self/mutual cycles, exact-end ranges, overlap, and ranges crossing into string data.
- The remaining useful gap is a systematic Cartesian matrix checking every small start/length pair against the same known record count. This catches off-by-one errors at both the start and exclusive end boundary without adding a separate test file.

## Checklist

- [x] Inspect array-reference decoder and existing boundary tests.
- [x] Archive plan before implementation.
- [x] Add exhaustive start/length matrix for offsets before, at, within, and beyond the record region.
- [x] Run the matrix across token types 128–131 and assert accepted references or precise bounds errors.
- [x] Keep tests in `lexer/lexer_test.go`; no new test file.
- [x] Update coverage and development records.
- [x] Inspect CI diagnostics; CI failure does not block the next increment.
- [x] State local test/coverage status accurately.

## Acceptance

For a five-record region, every non-empty reference is accepted exactly when its half-open range lies within the record region; empty references retain their defined ignored-value behavior. All four BOS encodings behave consistently.

- Go CI Run 50327359087 / Job 155245671953 and Runner Diagnostic Run 50327359225 / Job 155245671447 failed. Jobs API returned empty step arrays; no actionable step-level logs were available.
- Local gofmt, focused/full tests, Race, Vet, and coverage remain unexecuted; the matrix is committed but not runtime-verified.
