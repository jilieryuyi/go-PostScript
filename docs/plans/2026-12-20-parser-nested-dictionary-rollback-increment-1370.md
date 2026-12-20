# Increment 1370 — Nested dictionary rollback state regression

Date: 2026-12-20
Branch: `main`
Base commit: `45995fdaaa3593a2afe3064907544f09e8fdd487`

## Goal

Strengthen the nested dictionary mismatch regression so it verifies both parser
state dimensions after failure: the cursor returns to the outer dictionary
opening token and the nesting depth is fully unwound. Verify the cached second
Parse call preserves the same clean state.

## Plan and status

| Item | Work | Status |
|---|---|---|
| 1370.1 | Review nested dictionary rollback regression and related direct-depth tests | [x] Complete |
| 1370.2 | Assert depth is zero after nested dictionary parse failure | [x] Complete |
| 1370.3 | Assert cached failure leaves cursor and depth unchanged | [x] Complete |
| 1370.4 | Keep the regression in existing `parser/parser_test.go` | [x] Complete |
| 1370.5 | Run focused Parser tests, full tests, Race, Fuzz, coverage, formatting and Vet through CI | [ ] Pending |

## Change

Only the existing `TestParseNestedDictionaryFailureRollsBackAndCachesError`
was strengthened. No production code changed and no test file was added.

## CI notes

- Workflow `.github/workflows/ci.yml` runs on pushes to `main` only when Go
  source, `go.mod`, `go.sum`, or workflow files change; documentation-only
  commits do not trigger it.
- The older source CI #50593198339 was still queued with no steps/logs at the
  previous inspection. This source-test commit is intended to trigger fresh CI.
- No test pass is claimed until the new run completes.
