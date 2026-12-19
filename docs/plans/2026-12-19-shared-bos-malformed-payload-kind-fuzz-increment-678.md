# Increment 678 — Shared BOS malformed payload-kind isolation fuzzing

- Date: 2026-12-19
- Branch: `main`
- Status: Planned; implementation in progress
- Module: `parser`
- Scope: broaden shared malformed-leaf coverage beyond the integer payload case from increment 677. Fuzz malformed BOS payload classes while two parent roots converge on the same bad record, then verify an independent valid scalar remains usable.
- Existing coverage review: increment 677 already covers malformed integer payload text, identical errors from two roots, caller-owned path marks, independent-root success, and deterministic retry. This increment targets distinct validation branches: real fixed-point scale, name payload type, string length metadata, and negative array-reference offset.
- Test placement: extend `parser/parser_test.go`; do not create another test file.
- Acceptance criteria:
  - [ ] Add bounded fuzz coverage selecting among four malformed BOS record classes.
  - [ ] Assert the exact expected SyntaxError message and source position for each class.
  - [ ] Assert both converging roots fail identically and caller-owned true/false path marks are restored without leaked traversal marks.
  - [ ] Assert an independent valid integer object still materializes correctly after failures.
  - [ ] Assert retrying a failed root returns the same error and preserves path state.
  - [ ] Keep tests in `parser/parser_test.go`; no production change unless a defect is exposed.
  - [ ] Update the plan, development log, and development status.
  - [ ] Record CI and local execution honestly; unavailable CI or Runner failures do not block the next increment.
- CI policy: CI failures do not block independent increments. Do not claim tests, fuzzing, race checks, vet, or coverage passed without actual execution.
