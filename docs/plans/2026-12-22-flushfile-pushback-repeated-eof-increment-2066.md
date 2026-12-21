# Increment 2066 — flushfile pushback and repeated EOF

## Scope
Validate the lifecycle after flushfile discards a wrapper-level pushed-back byte and drains the underlying buffered reader to EOF.

## Work
- [x] Prefetch bytes from a buffered reader and push back the last byte.
- [x] Execute PostScript flushfile and verify UnreadByte is no longer eligible.
- [x] Execute read after flushfile twice; both calls return false at EOF and the underlying closer runs exactly once.
- [x] Reuse the existing flushfile operator test group in vm/vm_test.go.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, coverage, and inspect hosted CI.

## Implementation
Test commits: ab07b9d5415ba8f4acf39e328509f74d2ed446fb (regression), 4d875125265db9e4568d29077c26f45668736a94 (formatting).

## Status
Regression coverage committed. No production change was justified: File.Flush clears wrapper pushback after successful drain, records EOF, and readStreamByte closes the file once on first observed EOF while subsequent reads of a closed readable file remain EOF. Runtime validation and hosted CI are pending; no test pass is claimed.
