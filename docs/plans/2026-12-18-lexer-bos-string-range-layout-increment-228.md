# BOS string/name payload range layouts — Increment 228

## Goal

Exercise legal payload layouts that are distinct from the already-covered exact shared string range: partial overlap, adjacent ranges, reverse object-order offsets, gaps inside payload data, and mixed name/string ranges.

## Audit findings

- Existing tests cover two strings sharing an identical payload range, empty-string ignored offsets, malformed offsets adjacent to empty strings, record-boundary starts, partial-record overlap, and out-of-range offsets.
- The decoder computes the record boundary from the earliest non-empty string/name offset and slices each payload independently. Tests do not yet demonstrate the behavior for partial overlaps, adjacent slices, non-monotonic offsets, internal gaps, or mixed name/string references.

## Checklist

- [x] Inspect decoder and existing string/name boundary tests.
- [x] Archive plan before implementation.
- [x] Add compact valid-layout cases for partial overlap, adjacency, reverse offsets, internal gaps, and mixed name/string data.
- [x] Run cases across BOS token types 128–131 and assert decoded values and record count.
- [x] Keep tests in `lexer/lexer_test.go`; no new test file.
- [x] Update coverage and development records.
- [x] Inspect CI diagnostics; CI failures do not block development.
- [x] State local test and coverage status accurately.

## Acceptance

All five layouts decode consistently across all four encodings, preserve each object's exact byte slice, and do not mistake payload bytes for additional object records.

- Go CI Run 50327744504 / Job 155246996578 and Runner Diagnostic Run 50327744459 / Job 155246995944 failed. Jobs API returned empty step arrays; no actionable step-level logs were available.
- Local gofmt, focused/full tests, Race, Vet, and coverage remain unexecuted; these cases are committed but not runtime-verified.
