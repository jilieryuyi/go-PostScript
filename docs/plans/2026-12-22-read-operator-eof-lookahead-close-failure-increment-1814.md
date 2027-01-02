# Increment 1814 — EOF close failure during reader lookahead

## Goal
Cover EOF reached by a read operator's lookahead logic rather than its main data loop. In particular, a CR-terminated `readline` performs a second read to distinguish CR from CRLF, and `readhexstring` may hold a pending high nibble when it probes for EOF. A host Close error during either probe must be surfaced without partially committing the destination string or consuming operands.

## Scope
- Extend the existing VM file-stream tests in `vm/vm_test.go`; do not add a test file.
- Cover CR followed by EOF where the closer fails during `readline` lookahead.
- Cover a single final hex nibble where the closer fails during `readhexstring` EOF detection.
- Assert `errors.Is` matches the host close error, the original target string and operand stack remain unchanged, and the file reaches terminal closed state with exactly one host Close call.
- Retry each operator against the terminal file and assert deterministic empty-substring / false results without a second Close.
- Run focused/full tests, race, configured fuzz, vet, Lexer/Parser coverage, and hosted CI; fix evidenced issues and continue development even while CI is queued.

## Progress
- [x] Add grouped `readline` CR-lookahead and `readhexstring` pending-high-nibble EOF-close-failure regression cases to `vm/vm_test.go`.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, vet, and Lexer/Parser coverage gates.
- [ ] Inspect and remediate hosted CI results.

Status: regression tests committed in `53d8e27`; implementation complete, validation pending.
