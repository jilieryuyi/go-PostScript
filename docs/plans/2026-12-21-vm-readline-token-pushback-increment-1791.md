# Increment 1791 — share readline bare-CR pushback with token

## Goal
Verify that a non-LF byte read ahead by readline after a bare CR is returned to the shared file stream and can be consumed by a different file operator, not only by a second readline call.

## Scope
- Extend vm/vm_test.go with one focused cross-operator regression test.
- Feed "line\rnext " through vmChunkedTerminalReader (one byte per read, deferred EOF).
- Assert readline returns "line" / true, then token consumes the pushed-back "next" as a literal name / true.
- Assert the deferred EOF remains pending through tokenization and is closed exactly once when the next token operation observes EOF.
- Reuse existing reader/closer test helpers; no production changes or new files.

## Progress
- [x] Audited readline's CR lookahead/UnreadByte path and file-token scanner's shared File reads.
- [x] Added cross-operator readline-to-token pushback coverage, including deferred EOF lifecycle.
- [ ] Run gofmt, focused/full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Monitor hosted CI and repair evidenced failures.

Status: regression coverage committed; validation pending.
Source commits: f85568bcd1993023b3e9004b26d95a044dfc3841, d27f1cc709947a1aabfc06f548633c23c0acb01a.
