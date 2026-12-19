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
- [x] Add grouped same-offset EOF coordinate consistency tests in `parser/parser_test.go`: reject forward and backward same-line column movement at an unchanged byte offset, while accepting an EOF exactly equal to the preceding end position.
- [x] No production correction: the existing validator rejects both coordinate movements through backward-coordinate and offset/column-delta checks.
- [ ] Run gofmt, focused/full tests, race, fuzz, Vet, and coverage where execution is available; do not claim unavailable checks.
- [x] Inspect CI for test commit `08e923c32ac9de90e35eda74233955f0f6e38c97`: no workflow runs and no combined-status entries were returned; Runner Diagnostic #2683 (`50510647179`) remains queued without logs/steps.
- [ ] Update development plan, status, log, and this plan with exact outcomes.

## Guardrails
- Keep Parser tests grouped in the existing test file.
- Byte offset equality does not authorize line/column movement.
- Preserve exact-coordinate zero-width EOF acceptance.
- Do not claim runtime checks without execution output.
