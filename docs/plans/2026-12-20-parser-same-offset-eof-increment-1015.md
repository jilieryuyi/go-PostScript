# Increment 1015 — Same-offset coordinate consistency at EOF

Date: 2026-12-20
Branch: `main`
Base: `2f37b77dd758ccd6e11d5cd9abdf68107a152c1b`

## Goal
Close the Parser boundary where EOF has the same byte offset as the previous token end but reports a different line/column coordinate.

## Scope
- Add a table-driven regression to `parser/parser_test.go`.
- Cover same-offset EOF with a forward same-line column change and a backward line/column change; both must be rejected.
- Include a valid same-offset EOF with identical complete coordinates as a control.
- Assert error class/message and exact error position.
- No production change unless a reproducible acceptance defect is found.

## Checklist
- [x] Inspect current source-order and offset/coordinate-delta validation.
- [x] Archive plan before implementation.
- [ ] Add grouped same-offset EOF coordinate consistency tests in `parser/parser_test.go`.
- [ ] Apply minimal production correction only if tests expose a defect.
- [ ] Run gofmt, focused/full tests, race, fuzz, Vet, and coverage where execution is available; do not claim unavailable checks.
- [ ] Inspect current CI workflow runs and job/log state.
- [ ] Update development plan, status, log, and this plan with exact outcomes.

## Guardrails
- Keep Parser tests grouped in the existing test file.
- Byte offset equality does not authorize line/column movement.
- Preserve exact-coordinate zero-width EOF acceptance.
- Do not claim runtime checks without execution output.
