# Increment 1684 — Mixed token/read file stream continuity

Date: 2026-12-21
Branch: `main`
Base: `f1f7d3cf3391bfa837451fa0ae5e64a8f02fd4e7`

## Goal
Verify that the PostScript `token` and `read` operators share one coherent file position when used consecutively on the same input file.

## Scope
- Cover `read` followed by `token` on the same file.
- Cover `token` followed by `read` on the same file.
- Assert exact returned object kinds/values, true status flags, clean operand-stack boundaries, and that the file remains open.

## Checklist
- [x] Add both mixed-operation orders to the existing VM test suite.
- [x] Reuse `vm/vm_test.go`; no new test file.
- [ ] Run gofmt and focused VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser coverage gates.
- [ ] Reconcile hosted CI and repair evidenced failures.

## Guardrails
- Do not add buffering in either operator without proving shared file-position semantics.
- Preserve stack atomicity and existing file lifecycle behavior.
- Do not mark test gates complete without execution evidence.
