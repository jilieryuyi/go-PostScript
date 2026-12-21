# Increment 1816 — data-plus-error reader recovery

## Goal
Exercise the Go `io.Reader` contract where a single `Read` returns both `n > 0` and a non-EOF error. The file wrapper must deliver the bytes first, defer the accompanying error to the next read, and permit a later operator retry without losing stream position or partially committing string destinations.

## Scope
- Add grouped `readstring` and `readhexstring` tests to `vm/vm_test.go`; no new test file.
- Use the existing sequenced reader fixture with a first step containing data plus a transient error, followed by recoverable data and EOF.
- Assert the first operator call surfaces the deferred error, leaves operands and target unchanged, and keeps the file open.
- Retry and assert deterministic data/substring/flag results, correct handling of a discarded partial hex nibble, and no premature close.
- Run focused/full tests, race, configured fuzz, vet, Lexer/Parser coverage, and hosted CI; remediate observed failures while continuing development.

## Progress
- [x] Add grouped `readstring` / `readhexstring` data-plus-error recovery cases to `vm/vm_test.go`.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, vet, and Lexer/Parser coverage gates.
- [ ] Inspect and remediate hosted CI results.

Status: regression coverage committed in `61531d6` and refined in `a7bc4d9`; validation pending.
