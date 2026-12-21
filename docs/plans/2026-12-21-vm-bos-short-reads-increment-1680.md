# Increment 1680 — BOS and ASCII tokens across short reads

Date: 2026-12-21
Branch: `main`
Base: `5cbf9d79a6c01c633be3e370371fcd24b141dfd6`

## Goal
Exercise file-token parsing when the underlying reader supplies the BOS header, binary payload, and following ASCII token in deliberately short successful reads rather than one large read.

## Scope
- Add a table-driven test in `vm/vm_test.go` using a small chunk-limiting reader.
- Cover four BOS encodings, normal and extended headers, and one-byte/three-byte read limits (16 cases).
- Verify BOS `[42]` and the following literal name `x` are returned as separate tokens and the file remains open before EOF.

## Checklist
- [x] Add reusable chunk-limiting reader helper.
- [x] Cover all 16 encoding/header/chunk-size combinations.
- [x] Verify token values, token boundaries, and pre-EOF file lifecycle.
- [ ] Run gofmt and focused VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser coverage gates through hosted CI.
- [ ] Reconcile CI results and fix evidenced failures.

## Guardrails
- Do not claim tests passed without runner evidence.
- Keep related file-token tests in the existing VM test file.
