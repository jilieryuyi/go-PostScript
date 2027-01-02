# Increment 1062 — BOS empty-reference error classification

## Objective
Correct a stale Parser regression expectation found in the Go CI #3155 race diagnostic. Negative BOS array-reference components and non-negative offsets beyond the sequence are distinct validation failures and must assert their respective diagnostics.

## Scope
- Update the existing `TestBinaryObjectNodeEmptyArrayReferenceOffsetBoundaries` in `parser/parser_test.go`.
- Use table-driven invalid cases with exact expected messages:
  - negative offset: `binary array reference has negative offset or length`
  - offset beyond sequence: `binary array reference is outside sequence`
- Preserve caller path state assertions.
- No production change and no new test file.

## Acceptance criteria
- [ ] Both invalid offset classes assert their exact diagnostics.
- [ ] Parser focused/full tests, race, fuzz, vet, and coverage are rerun when CI becomes available.
- [ ] Continue triaging independent CI failures incrementally; do not mark unrelated failures complete.
- [ ] Update the development plan, status, and log.
