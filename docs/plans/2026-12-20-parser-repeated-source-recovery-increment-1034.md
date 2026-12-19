# Increment 1034 — Repeated source recovery across composite kinds

Date: 2026-12-20
Branch: `main`
Base: `5dd004e8d94baf0f7fbbafb32f7abc1a9f06ad8b`

## Goal
Extend caller-directed recovery coverage from a single malformed source region to multiple independent malformed roots separated by valid composites. Exercise Array and Dictionary roots with different innermost mismatched closers and Form Feed-terminated comments.

## Scope
- Keep all tests in existing `parser/parser_test.go`; do not add another test file.
- Source sequence: valid Array, malformed nested Array/Procedure/Dictionary, valid Procedure, malformed Dictionary/Procedure, valid Array, valid Dictionary, EOF.
- Verify each failure's diagnostic position, rollback, deterministic retry, caller-directed skip to the matching outer delimiter, and zero depth.
- Verify subsequent valid ASTs and final EOF state.
- No production change unless a reproducible defect is found.

## Checklist
- [x] Inspect existing recovery helpers/tests and confirm the existing test file is the right location.
- [x] Add a focused regression covering two distinct malformed roots and interleaved successful composites.
- [x] Review both Go Form Feed escapes and assert exactly two runtime Form Feed bytes; verify each mismatch diagnostic points to the first offending closer, retries preserve the same error and rollback state, and the token-kind stack ignores mismatched closers while locating each actual outer boundary. Confirm final Dictionary AST `/c 6` and EOF expectations.
- [x] Update plan/status and inspect CI for final test commit `df2297fe8d215b68d44fc668a3fa3bbb0c0aa9aa`; no workflow run is currently returned.
- [ ] Run gofmt and focused/full tests when a Go execution runner is available; no local Go execution runner is exposed by the current GitHub editing connection, so no test pass is claimed.
