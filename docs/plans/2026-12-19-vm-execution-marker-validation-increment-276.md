# Increment 276 — execution-marker metadata validation

## Goal
Validate control-marker metadata at the point where it enters the execution stack and again before interpreter dispatch. Malformed internal state must return deterministic errors, not silently terminate a repeat or reach invalid procedure scheduling.

## Audit findings
- The interpreter rejected nil markers but did not validate non-nil marker kinds or their associated procedure metadata.
- An unknown marker kind was handled only in the dispatch switch, while malformed repeat counts could silently behave like a completed repeat.
- `pushProcedureScope` accepted markers whose procedure object was not a ProcedureKind object.

## Scope and checklist
- [x] Add `validateExecutionMarker` for known marker kinds, procedure object kind, and positive repeat remaining count.
- [x] Validate marker metadata before pushing a procedure scope.
- [x] Validate marker metadata before consuming execution budget and dispatching a marker.
- [x] Add table-driven tests for unknown kind, invalid procedure kind, zero repeat count, and negative repeat count.
- [x] Add interpreter regression coverage for unknown marker error, execution stack backing-slot cleanup, and restoration of the prior context stack pointer.
- [x] Keep tests in existing `vm/vm_test.go`; no new test file.
- [x] Archive this increment and update cumulative development records.
- [ ] Run gofmt and focused VM tests.
- [ ] Run `go test ./...`.
- [ ] Inspect CI job steps and record whether test commands actually executed.

## Validation policy
Do not claim tests passed unless commands actually ran. CI runner failures with empty job-step lists are infrastructure failures and do not block subsequent increments.


## CI validation record
- Test commit: `77ffe710c779b35cab90762483d73e13ab5beaa9`.
- Runner Diagnostic run `50345150269` (job `155307672958`) and Go CI run `50345150038` (job `155307745911`) both failed with `steps=null` and no job log URLs.
- Neither job exposed executed steps; gofmt, focused VM tests, and `go test ./...` remain unverified. No pass is claimed.
