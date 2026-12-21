# Increment 1674 — BOS-to-ASCII string and name continuity

Date: 2026-12-21
Branch: `main`
Base: `6d4025d5db8da7943529c0d064b5737b4d1ff126`

## Goal
Extend the file-token boundary checks beyond atomic names: after a BOS sequence, successive `token` calls must return a parenthesized ASCII string and the following literal name without crossing token boundaries.

## Scope
- Add one table-driven integration test beside the existing BOS file-token tests in `vm/vm_test.go`.
- Cover four BOS variants and both normal and extended headers (eight cases).
- Invoke the public VM `token` operator three times on one file: BOS object, ASCII string, then literal name.
- Keep the test in the existing VM test file; no new test file.

## Checklist
- [x] Inspect the existing BOS-to-ASCII name boundary matrix and reuse its encoding/header combinations.
- [x] Add consecutive BOS → string → name assertions, including decoded string contents and success flags.
- [ ] Run gofmt and focused VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser coverage gates through hosted CI.
- [ ] Reconcile CI results and fix any evidenced failures.

## Guardrails
- Keep same-module cases together in `vm/vm_test.go`.
- Do not claim test success without runner evidence.
- Commit this increment atomically; do not cancel active CI runs unnecessarily.
