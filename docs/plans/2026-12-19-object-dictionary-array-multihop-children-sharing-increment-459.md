# Increment 459 — Dictionary → Array multi-hop Children sharing

## Goal
Cover the composed shallow-copy contract across Dictionary.Entries, ArrayFrom, and Array.Values: each API detaches its own outer slot slice while nested structural Object.Children backing storage remains shared across the reference graph.

## Scope
- Add one focused regression test to existing `object/object_test.go`; no new test file.
- Store a structural composite containing a nested structural composite in a Dictionary.
- Traverse through an Entries snapshot, ArrayFrom, and Values snapshot.
- Verify mutation of the nested Children leaf is visible from the original Dictionary.
- Verify replacing outer Entry / Array / Values slots does not replace the corresponding source slots.
- Verify a fresh snapshot after mutations observes the shared leaf but not detached slot replacements.
- No production changes unless a concrete defect is demonstrated.

## Checklist
- [x] Inspect existing Dictionary and Array shallow snapshot tests and implementations.
- [x] Identify missing composed multi-hop API coverage.
- [x] Archive incremental plan.
- [ ] Add grouped regression test to `object/object_test.go`.
- [ ] Run gofmt, focused object tests, and `go test ./...`; record actual outcomes.
- [ ] Inspect push CI and Runner Diagnostic; CI failure does not block progress.
- [ ] Update `docs/DEVELOPMENT_STATUS.md` and `docs/DEVELOPMENT_LOG.md`.

## Test organization
Keep the test with existing Dictionary/Array snapshot tests in `object/object_test.go`.

## Validation policy
Do not report tests as passing unless actually executed. Distinguish unavailable CI from a passing workflow.
