# Increment 1675 — BOS-to-ASCII composite token continuity

Date: 2026-12-21
Branch: `main`
Base: `f77d27a2c46d8c24c6dafe1ebd283711e4982b61`

## Goal
Verify that a BOS object can be followed by nested ASCII composite objects in successive VM file `token` calls without consuming or corrupting later token boundaries.

## Scope
- Extend the existing VM file-token BOS matrix in `vm/vm_test.go`.
- Cover four BOS encodings and normal/extended headers (eight cases).
- Read a BOS root, nested ASCII array, nested ASCII dictionary, and trailing literal name from one file.
- Keep tests in the existing VM test file; add no helper or standalone test file.

## Checklist
- [x] Inspect existing composite-token and BOS boundary tests.
- [x] Add eight consecutive-read cases covering nested arrays, dictionaries, and the following literal name.
- [x] Keep all cases grouped in `vm/vm_test.go`.
- [ ] Run gofmt and focused VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser coverage gates through hosted CI.
- [ ] Reconcile CI results and fix evidenced failures.

## Guardrails
- Do not claim tests passed without runner evidence.
- Keep the increment atomic and update the shared development tracking files.
