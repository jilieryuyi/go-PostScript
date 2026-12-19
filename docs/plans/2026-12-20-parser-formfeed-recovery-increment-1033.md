# Increment 1033 — Caller-directed recovery after a Form Feed nested-delimiter failure

Date: 2026-12-20
Branch: `main`
Base: `8e199a8a5543c8cec05f7d71918c7c16b1bbf70d`

## Goal
Exercise an end-to-end source case in which a valid top-level prefix precedes a malformed nested composite containing an FF-terminated comment, and a valid independent composite follows it. Verify the parser rolls back the failed composite and can recover when the caller explicitly skips the known malformed token range.

## Scope
- Add one focused test to existing `parser/parser_test.go`; no new test file.
- Tokenize real PostScript source containing a Form Feed comment boundary.
- Parse the valid prefix, trigger nested mismatched closer failure, verify cursor/depth rollback and exact diagnostic token position, explicitly skip the malformed token range, then parse the later valid Array and reach EOF.
- No production change unless a reproducible defect is found.

## Checklist
- [x] Inspect existing caller-directed recovery, repeated-failure, nested mismatch, and Form Feed tests.
- [x] Archive this plan before implementation.
- [ ] Add the real-source recovery regression in `parser/parser_test.go`.
- [ ] Verify actual Form Feed byte, token indices, offending token, cursor/depth transitions, and recovered AST.
- [ ] Inspect CI and record actual state without claiming unavailable tests passed.
- [ ] Update this plan, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_PLAN.md`.
- [ ] Run gofmt and focused/full tests when a Go execution runner is available.
