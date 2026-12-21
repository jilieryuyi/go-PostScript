# Increment 1678 — Closed-file retry after BOS EOF

Date: 2026-12-21
Branch: `main`
Base: `e113400cd37b86093bee787a8d79c925ff66a5d8`

## Goal
Verify that a second `token` request after the BOS/ASCII sequence has reached EOF and closed its file is reported as a closed-file error, rather than being misreported as another clean EOF.

## Scope
- Extend the existing `TestTokenFileOperatorBOSFollowedByEmptyCompositesAndEOF` in `vm/vm_test.go`.
- Reuse all four BOS encodings and both header formats (eight cases).
- Assert the retry leaves the operand stack unchanged and does not invoke the underlying closer a second time.

## Checklist
- [x] Add closed-file retry assertion to the existing table-driven test.
- [x] Verify stack atomicity on the retry error.
- [x] Verify close remains exactly-once.
- [ ] Run gofmt and focused VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser coverage gates through hosted CI.
- [ ] Reconcile CI results and fix evidenced failures.

## Guardrails
- Do not claim tests passed without runner evidence.
- Keep related tests in the existing VM test file.
