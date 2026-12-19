# Increment 1022 — Nested delimiter ownership after comments

Date: 2026-12-20
Branch: `main`
Base: `dedd548193ead07df205e14a4eb3ce215bfe522b`

## Goal
Exercise nested delimiter ownership when comments and mixed line endings occur immediately before a mismatched closer at different nesting levels. Confirm diagnostics point to the offending closer rather than the comment/newline and that the parser reports the delimiter owned by the currently innermost composite.

## Scope
- Extend the existing `TestNestedDelimiterOwnershipAcrossCompositeLevels` table in `parser/parser_test.go`.
- Add CRLF, CR, and LF comment-terminated cases covering innermost Dictionary, middle Procedure, and outer Dictionary ownership.
- Reuse the existing source-position calculation and exact diagnostic assertions.
- No new test file; no production change unless a concrete defect is found.

## Checklist
- [x] Inspect main, existing nested delimiter ownership cases, and CI state for Increment 1021.
- [x] Archive this plan before implementation.
- [x] Add three mixed-newline comment fixtures to the existing test table.
- [ ] Run gofmt and focused/full tests where execution is available; do not claim unavailable checks.
- [x] Inspect CI: CI for test commit `9d213e2863c66020b2603748396dc0fad6b1e5be`: Go CI #3088 (`50512893408`) is pending with zero jobs allocated; Runner Diagnostic #2702 (`50512893436`) is queued. Combined status has no entries. No executable test output is available; no pass is claimed.
- [x] Update development plan, status, and this plan.

## Guardrails
- Preserve the first mismatched closer and its exact byte/line/column location.
- Do not duplicate the existing position helper or create a separate test file.
