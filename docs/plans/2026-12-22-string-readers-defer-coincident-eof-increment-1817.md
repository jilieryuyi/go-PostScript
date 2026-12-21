# Increment 1817 — string readers defer coincident data-and-EOF

## Goal
Verify that a reader returning a final byte together with `io.EOF` does not cause a string-reading operator to close the file prematurely when that byte exactly fills the destination. The data must be committed as a complete result; EOF cleanup happens only when a later read observes the deferred EOF.

## Scope
- Extend `vm/vm_test.go` with grouped `readstring` and `readhexstring` exact-fit cases.
- Use sequenced reads so the final byte is returned with `io.EOF` in the same underlying call.
- Assert exact-fit results are complete, the file remains open, and the closer has not run.
- Invoke `read` afterward and assert it observes EOF, closes once, and returns the standard false result.
- Run focused/full tests, race, configured fuzz, vet, Lexer/Parser coverage, and hosted CI; fix evidenced failures without pausing development.

## Progress
- [x] Add grouped `readstring` / `readhexstring` exact-fit coincident data-plus-EOF regression cases to `vm/vm_test.go`.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, vet, and Lexer/Parser coverage gates.
- [ ] Inspect and remediate hosted CI results.

Status: regression coverage committed in `7b30a04`; validation pending.
