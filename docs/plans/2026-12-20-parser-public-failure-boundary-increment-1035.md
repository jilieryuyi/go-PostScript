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
- [x] Add table-driven `TestParseFailureAfterSuccessfulRootsPreservesFailedCompositeBoundary` to existing `parser/parser_test.go` for nested Procedure failures inside Array and Dictionary roots.
- [x] Review token lookup to identify the failed root by source offset and search for the first matching closer only after that root; assert exact error position, nil partial Program, cursor rollback to failed top-level opener, depth zero, and identical cached error on repeated Parse().
- [x] Inspect CI for test commit `61abcee6131b886c7febdb50284ce29583110991`; Go CI #3108 (`50515848419`) is pending and Runner Diagnostic #2722 (`50515848405`) is queued with its validation job queued. No logs are available.
- [ ] Run gofmt and focused/full tests when a Go execution runner is available; no local Go execution runner is exposed by the current GitHub editing connection, so no test pass is claimed.