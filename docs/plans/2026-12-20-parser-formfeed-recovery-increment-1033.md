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
- [x] Add `TestParseCompositeFailureAllowsSourceBasedRecoveryAfterFormFeed` in the existing `parser/parser_test.go`.
- [x] Review fixture and correct both source and assertion literals to use actual Form Feed byte `0x0c`; verify expected token ordering, offending closer at token index 6, rollback cursor/depth, explicit skip to index 10, recovered Array AST, and EOF.
- [x] Inspect CI: no workflow run is currently returned for corrected commit `2e093daa45cc3d18ade5bf5b813fa5b39c4c2b99`; previous Go CI #3102 (`50514825579`) remains pending with zero jobs, and Runner Diagnostic #2716 (`50514825549`) remains queued. No test output is available.
- [x] Update this plan, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_PLAN.md`.
- [ ] Run gofmt and focused/full tests when a Go execution runner is available; no local execution runner is exposed by the current GitHub editing connection.
