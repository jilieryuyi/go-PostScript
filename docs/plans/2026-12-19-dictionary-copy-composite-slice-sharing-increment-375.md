# Increment 375 — Dictionary CopyFrom composite slice sharing and metadata

## Goal
Pin down the shallow-copy contract for composite Object values copied through Dictionary.CopyFrom: top-level dictionary entries are detached, while Object metadata is preserved and composite Children slices remain shared.

## Checklist
- [x] Inspect existing CopyFrom tests and the Entries shallow-snapshot contract; avoid creating a duplicate test file.
- [x] Add one grouped regression test to object/object_test.go.
- [x] Verify Array kind, Executable, Start, and End metadata survive CopyFrom unchanged.
- [x] Verify source and destination observe mutations to the shared Children backing array in both directions.
- [x] Verify replacing the source's top-level Object does not replace the destination's copied Object header.
- [x] Verify editing an Entries snapshot's top-level Object does not replace the stored destination value.
- [ ] Run gofmt, focused Dictionary tests, and go test ./...; execution remains unverified in this environment.
- [x] Keep tests grouped in object/object_test.go; no new test file and no production-code changes.

## Scope
Test-only increment. This test documents shallow composite-value sharing, not recursive deep-copy behavior. CI failures remain non-blocking, but unexecuted tests must not be reported as passing.
