# Increment 1815 — full-buffer reads defer EOF close

## Goal
Verify that `readstring` and `readhexstring` do not probe beyond a completely filled destination string. Reaching the destination length is a successful complete read, not proof that the stream reached EOF; automatic close and host Close errors must be deferred until a later read actually observes EOF.

## Scope
- Add grouped tests to `vm/vm_test.go`; do not add a test file.
- For exact-fit input, assert each string reader returns a full substring and true while the file remains open and the host closer has not been called.
- Then invoke `read` to observe EOF and assert the host Close error is surfaced, the file operand remains on the stack, and the file is terminally closed exactly once.
- Keep the cases grouped by file-stream operator and preserve `errors.Is` checks.
- Run focused/full tests, race, configured fuzz, vet, Lexer/Parser coverage, and monitor CI; fix evidenced failures without pausing further development.

## Progress
- [x] Add exact-fit `readstring` / `readhexstring` EOF-deferral regression cases to `vm/vm_test.go`.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, vet, and Lexer/Parser coverage gates.
- [ ] Inspect and remediate hosted CI results.

Status: test implementation committed in `a253d95`; validation pending.
