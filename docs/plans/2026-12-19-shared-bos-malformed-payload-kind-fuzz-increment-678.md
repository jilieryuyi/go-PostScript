# Increment 678 — Shared BOS malformed payload-kind isolation fuzzing

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; execution pending
- Module: `parser`
- Scope: broaden shared malformed-leaf coverage beyond the integer payload case from increment 677. Fuzz malformed BOS payload classes while two parent roots converge on the same bad record, then verify an independent valid scalar remains usable.
- Existing coverage review: increment 677 already covers malformed integer payload text, identical errors from two roots, caller-owned path marks, independent-root success, and deterministic retry. This increment targets distinct validation branches: real fixed-point scale, name payload type, string length metadata, and negative array-reference offset.
- Test placement: extend `parser/parser_test.go`; do not create another test file.
- Acceptance criteria:
  - [x] Add bounded fuzz coverage selecting among four malformed BOS record classes.
  - [x] Assert the exact expected SyntaxError message and source position for each class.
  - [x] Assert both converging roots fail identically and caller-owned true/false path marks are restored without leaked traversal marks.
  - [x] Assert an independent valid integer object still materializes correctly after failures.
  - [x] Assert retrying a failed root returns the same error and preserves path state.
  - [x] Keep tests in `parser/parser_test.go`; no production change unless a defect is exposed.
  - [x] Update the plan, development log, and development status.
  - [x] Record CI and local execution honestly; unavailable CI or Runner failures do not block the next increment.
- CI policy: CI failures do not block independent increments. Do not claim tests, fuzzing, race checks, vet, or coverage passed without actual execution.

- Implementation: `parser/parser_test.go`, `FuzzBinaryObjectNodeSharedMalformedPayloadKinds`.
- Four malformed classes: real scale metadata, name payload type, string length mismatch, and negative BOS array-reference offset.
- Each fuzz input checks stable errors across two roots sharing the malformed record, exact source position, caller path-map restoration, independent valid integer parsing, and deterministic retry.
- No production changes and no new test file.
- Test commit: `ecbb34ae7aeb4865cc928e295993c5061881139d`.
- Static review: completed. Local gofmt, focused/full tests, active fuzzing, race testing, vet, and coverage have not been executed; no pass or coverage result is claimed.
- Push workflow lookup for the test commit returned no workflow runs. This does not block the next increment.
