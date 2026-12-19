# Increment 1035 — Public Parse failure boundary after successful roots

Date: 2026-12-20
Branch: `main`
Base: `623effa4428c8df2a537d5bc019907001f004e8a`

## Goal
Verify public Parse() failure atomicity when one or more top-level roots have parsed successfully before a later deeply nested composite fails.

## Scope
- Add one table-driven regression to existing `parser/parser_test.go`; no new test file.
- Use real PostScript source with a valid atomic root and valid composite root, followed by a malformed mixed nested composite and a later valid root.
- Assert Parse() returns no partial Program, reports the exact mismatched closer, leaves cursor at the failed top-level composite opener after nested rollback, restores depth to zero, and returns the same cached error on repeat calls.
- No production change unless a reproducible defect is found.

## Checklist
- [x] Inspect Parse(), parseTokens(), parseComposite(), and existing failure-cache/rollback tests.
- [x] Archive this increment plan before implementation.
- [ ] Add the public Parse() failure-boundary regression in existing parser test file.
- [ ] Verify token positions, cursor/depth state, nil partial Program, and cached error identity.
- [ ] Inspect CI for the test commit and update plan/status.
- [ ] Run gofmt and focused/full tests when a Go execution runner is available; do not claim unexecuted tests passed.