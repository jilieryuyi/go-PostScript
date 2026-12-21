# Increment 1813 — read-operator recovery after EOF close failure

## Goal
Audit and lock down the interaction between automatic input-file closure at EOF and a host closer that reports an error. A failed close must remain observable without losing already-read stream data or corrupting the operand stack; subsequent operations must see the terminal file state deterministically.

## Scope
- Extend the existing file-stream operator tests in `vm/vm_test.go`; do not create a new test file.
- Cover `read`, `readstring`, `readhexstring`, and `readline` using readers that reach EOF and a closer that fails exactly once.
- Assert the first close error is surfaced, the file is terminally closed, host Close is attempted exactly once, and operands / destination strings follow the operator's documented atomicity contract.
- Retry the same operator against the closed readable file and verify stable EOF behavior without a second host Close.
- Inspect whether the observed behavior matches PLRM file semantics before changing production code; preserve errors with `errors.Is`.
- Run focused tests, full tests, race, configured fuzz, vet, lexer/parser coverage, and monitor hosted CI. Repair evidenced failures without stopping subsequent increments.

## Progress
- [x] Confirmed current `readStreamByte` closes readable files when EOF is observed and returns a close error if cleanup fails.
- [x] Confirmed `object.File.Close` transitions to terminal closed state and releases endpoints even when the host closer fails.
- [x] Add grouped `readstring` / `readhexstring` EOF-close-failure recovery cases to `vm/vm_test.go`.
- [x] Add `read` EOF-close-failure coverage, including the successful final byte, surfaced close error, unchanged operand stack, and stable retry EOF result.
- [x] Add `readline` EOF-close-failure coverage, asserting atomic target preservation and stable empty-substring / false retry result.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, vet, and lexer/parser coverage gates.
- [ ] Inspect and remediate hosted CI results.

Status: all four read operators have regression coverage committed (`1e7e412`, `48426bb`, `2d53a2b`, `b4f49c7`); implementation complete, validation pending.
