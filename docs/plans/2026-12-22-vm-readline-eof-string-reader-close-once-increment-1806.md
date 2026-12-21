# Increment 1806 — string readers after readline EOF

## Goal
Verify EOF ownership and exactly-once file closure when a string reader follows readline, covering EOF observed by readline itself and EOF deferred to the next operation.

## Scope
- Extend the existing \`vm/vm_test.go\` file.
- Cover LF where readline stops before observing EOF, and bare CR where readline lookahead observes EOF.
- Follow each path with readstring and readhexstring.
- Assert empty substring, false completion, and exactly one underlying Close.
- No production change unless a reproducible defect is exposed.

## Progress
- [x] Audited shared EOF handling in readStreamByte and readline CR lookahead.
- [x] Added table-driven EOF/close-once regression coverage for both string readers and both EOF-observation paths.
- [x] Reused the existing VM test file; no new test file.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz, Vet, and lexer/parser coverage gates.
- [ ] Monitor hosted CI and remediate evidenced failures.

Status: regression test committed; validation pending.
