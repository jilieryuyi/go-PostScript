# Increment 472 — Nested view aliases across alternating growth

## Goal
Verify alias boundaries when an ancestor Children view and nested child views grow at different times.

## Scope
- Keep tests grouped in `object/object_test.go`.
- Force the parent-level local Children slice to reallocate while preserving copied nested slice payloads.
- Keep overlapping nested sibling views attached to a shared backing array.
- Grow one nested view beyond capacity and verify the sibling remains attached to the original backing array.
- Verify writes through the Array-stored nested Object still reach the shared prefix, while parent slot replacement remains local.
- No production changes unless a concrete defect is exposed.

## Checklist
- [x] Inspect main and prior nested Children growth coverage.
- [x] Add `TestArrayFromNestedViewsRetainAliasesAcrossAlternatingGrowth`.
- [x] Archive this incremental plan.
- [ ] Run gofmt and `go test ./object`.
- [ ] Run `go test ./...` and record actual outcome.
- [ ] Query Actions for the test commit; CI failures/unavailability do not block development.
- [ ] Update development status and log with exact validation results.

## Validation
Local formatting and tests have not yet been executed. Do not report them as passing.

## Implementation record
Test-only change; no new test files and no production code changes.
