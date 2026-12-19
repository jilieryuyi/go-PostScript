# Increment 1036 — Parse preflight versus runtime failure cursor boundary

Date: 2026-12-20
Branch: `main`
Base: `cf9e03cb3f5c6865e16833ee82ee3066c7d3c40d`

## Goal
Lock down the public Parse() cursor contract when a malformed token appears after valid top-level objects, distinguishing whole-stream preflight failures from runtime object failures.

## Scope
- Add a table-driven regression to the existing parser/parser_test.go; do not create another test file.
- Cases: declared Illegal token after valid roots; malformed atomic payload after valid roots; unknown token kind after valid roots.
- Assert Parse() returns no partial Program and reports the exact offending token position.
- Runtime failures must leave the cursor at the offending token with depth zero; preflight failures must leave the cursor at zero because no token has been consumed.
- Repeat Parse() and assert cached error identity and unchanged state.
- No production changes unless a regression reveals a defect.

## Checklist
- [x] Inspect public Parse(), parse(), parseTokens(), parseObject(), and existing preflight/runtime error tests.
- [x] Archive this increment plan before implementation.
- [ ] Add table-driven regression in existing parser/parser_test.go.
- [ ] Verify exact diagnostic positions, cursor distinction, zero depth, nil partial Program, and cached error identity.
- [ ] Inspect CI and update plan/status.
- [ ] Run gofmt and focused/full tests when a Go execution runner is available; do not claim unexecuted tests passed.