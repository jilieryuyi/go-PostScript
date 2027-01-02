# Increment 1788 — readhexstring odd-nibble EOF close-error atomicity

## Goal
Cover the pending high-nibble boundary when readhexstring reaches EOF but automatic input close fails.

## Scope
- Extend TestFileStringReadersPropagateCloseErrorsAfterPartialEOF in vm/vm_test.go.
- Add an odd-nibble readhexstring case with one hexadecimal digit before EOF.
- Reuse the existing table-driven assertions for close-error propagation, unchanged operand stack and destination string, terminal file state, and no repeated underlying Close on retry.
- No new test file or helper.

## Progress
- [x] Audited readstring, readhexstring, readline EOF handling and existing lifecycle tests.
- [x] Added the odd-nibble EOF-close-error case to the existing table-driven test.
- [ ] Run gofmt, focused/full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Monitor hosted CI and repair evidenced failures.

Status: regression coverage committed; validation pending.
Source commit: 9f8645ae820cef9d9b156ea0af859a458aa73ea8.
