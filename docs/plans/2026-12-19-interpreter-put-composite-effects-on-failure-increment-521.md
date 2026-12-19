# Increment 521 — Composite `put` effects after later failure

## Goal
Establish the failure boundary for successful `put` mutations to arrays, strings, and dictionaries.

## Checklist
- [x] Inspect `operatorPut` and composite-object mutation APIs.
- [x] Add focused subtests to existing `vm/vm_test.go` for array element, string byte, and dictionary entry mutations.
- [x] Follow each successful `put` with a sentinel operator failure and verify the mutation remains observable.
- [x] Keep tests grouped in the existing VM test file; no new test file.
- [x] No production change: this documents the current PostScript partial-execution boundary.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...`; not executed through the current GitHub connection.
- [ ] Record CI outcome.

## Findings
- `operatorPut` mutates the referenced composite object before consuming its three operands.
- Execute's error recovery restores interpreter/stack structure but does not snapshot the mutable backing contents of arrays, strings, or dictionaries.
- The test explicitly records that successful side effects preceding a later error remain in place; it does not imply that a failed `put` should partially mutate its target.

## Implementation
- Added `TestExecutePutMutationsSurviveLaterOperatorFailure` with array, string, and dictionary cases.
- Source commit: `0876b26db2d2aa9bae0d520508d17e77d3e19290`.
- Local formatting and Go tests: not executed; no passing result is claimed.
- CI: pending.
