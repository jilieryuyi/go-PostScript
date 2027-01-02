# Increment 1681 — Short-read BOS with deferred EOF

Date: 2026-12-21
Branch: `main`
Base: `0ee331342c309de2aef30df92fbbaad969983649`

## Goal
Verify that a reader returning its final data together with `io.EOF` does not truncate a complete BOS token or lose the following ASCII token, including under short reads.

## Scope
- Add a chunk-limited terminal reader to the existing VM test helpers.
- Cover four BOS encodings, normal and extended headers, and one-/three-byte read limits (16 cases).
- Verify BOS `[42]`, following literal name `x`, and exactly-once close when deferred EOF is observed.

## Checklist
- [x] Add terminal short-read helper returning final bytes with `io.EOF`.
- [x] Cover all 16 encoding/header/chunk-size combinations.
- [x] Assert token integrity and file lifecycle before and after EOF.
- [ ] Run gofmt and focused VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser coverage gates through hosted CI.
- [ ] Reconcile CI results and fix evidenced failures.

## Guardrails
- Do not report test success without execution evidence.
- Keep file-token tests together in `vm/vm_test.go`.
