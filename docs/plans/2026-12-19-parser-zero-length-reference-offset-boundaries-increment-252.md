# Increment 252 — zero-length BOS reference offset boundaries

## Goal
Verify the Parser's handling of externally supplied zero-length Type 9 array references at every valid object-table boundary, without confusing empty ranges with cycle traversal.

## Scope
- Add one focused regression test to the existing `parser/parser_test.go`.
- Cover zero-length references at offset 0, an interior offset, and exactly `len(Objects)`.
- Cover negative and past-end offsets as rejected inputs.
- Reuse a caller-owned traversal path containing a pre-existing mark and verify empty ranges neither add nor remove marks.
- No production change unless the test exposes a correctness defect; keep tests grouped by module.

## Checklist
- [x] Audit Increment 251 and existing empty-range Parser/Lexer coverage.
- [x] Identify missing Parser-level offset-boundary matrix (start/interior/end plus invalid offsets).
- [x] Add `TestBinaryObjectNodeEmptyArrayReferenceOffsetBoundaries` to the existing `parser/parser_test.go`.
- [x] Verify offsets 0, 1, and `len(Objects)` are accepted; negative and past-end offsets are rejected.
- [x] Verify caller-owned traversal marks are preserved for valid and invalid empty ranges.
- [x] Update cumulative development records and archive this plan.
- [x] Verify committed source and inspect CI state.

## Validation
- Runtime Go validation (gofmt, focused/full tests, Race, Vet, coverage) will be reported only if actually executed.
- CI failures are diagnostic and do not block the next increment.

## Status
Implementation and documentation archived. Runtime validation remains pending; GitHub Actions failed immediately without usable step-level diagnostics, and the follow-up run for the fixture correction (50335262262) also failed immediately; its job exposes no steps, so the failure cannot be attributed to the test.
