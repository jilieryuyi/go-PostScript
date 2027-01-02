# Increment 376 — Dictionary CopyFrom composite Children append boundaries

## Goal
Specify the slice-header boundary of the existing shallow-copy contract: CopyFrom preserves the composite Object's Children backing-array alias at copy time, but each copied Object retains its own slice length/capacity header. Appends within shared capacity can expose writes through reslicing; an append that reallocates detaches subsequent element mutations.

## Checklist
- [x] Inspect the Increment 375 test and keep related coverage in object/object_test.go.
- [x] Add grouped subtests for append within shared capacity and append beyond capacity.
- [x] Verify append updates only the appending slice header's length.
- [x] Verify elements written within the shared backing array remain visible through the other slice after reslicing.
- [x] Verify append beyond capacity reallocates and subsequent element mutation is isolated.
- [x] Keep production code unchanged; no new test file.
- [ ] Run gofmt, focused Dictionary tests, and go test ./...; execution is not available/confirmed in this turn.
- [x] Inspect push CI: Go CI run 50379966251 and Runner Diagnostic run 50379966247 both failed with empty step lists; no test command ran, classify as CI/runner infrastructure failure and continue.

## Semantics
This is intentionally a shallow-copy contract, not deep-copy behavior. Appending does not synchronize slice headers between copied Object values. The test uses local Object values returned by Get to make the header and backing-array behavior explicit.
