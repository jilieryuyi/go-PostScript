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
- [ ] Review fixture escaping, closer positions, token stack skip boundaries, and final AST expectations.
- [ ] Update plan/status and inspect CI for the final test commit.
- [ ] Run gofmt and focused/full tests when a Go execution runner is available; do not claim unexecuted tests passed.
