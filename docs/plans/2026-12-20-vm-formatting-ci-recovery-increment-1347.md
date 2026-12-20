# Increment 1347 — VM formatting cleanup and CI queue recovery

Date: 2026-12-20  
Branch: `main`

## Findings

- CI run #3511 for source revision `99b76c0c28984ad7785d55076cdc74884296b3eb` remained `pending` with its only `test` job `queued`; repeated inspection showed no runner allocation, steps, or logs.
- The current `vm/vm.go` `ExecutionContext` field block contained inconsistent tab alignment, matching the formatting class reported by historical CI #3491. This is a current-source formatting defect, not an assumption based on the old test failure.
- Parser tests remain consolidated in `parser/parser_test.go`; VM tests remain consolidated by module.

## Incremental plan and completion

- [x] Re-check #3511 status and job state before changing source.
- [x] Confirm the current `vm/vm.go` formatting defect directly from `main`.
- [x] Apply a formatting-only alignment correction to the `ExecutionContext` fields; no runtime behavior changed.
- [x] Commit the source correction on `main`: `8519222d0bb212f272cf5dc6ee22c40db737402e`.
- [ ] Confirm the new source revision receives a CI run and inspect its result.
- [ ] If the run starts, inspect complete logs and fix only failures reproduced on that revision.
- [ ] Require `go test ./...`, 100% Lexer/Parser statement coverage, race tests, fuzz checks, and `go vet` before declaring validation complete.
- [ ] Continue Parser language coverage work after the CI signal is reliable.

## CI handling

The workflow uses `cancel-in-progress: true`. The formatting correction creates a newer source revision and may supersede the stalled #3511 run. This is intentional: #3511 had remained queued without logs, so preserving an indefinitely unallocated job would block the confirmed cleanup. The new run must be observed; no test success is claimed here.

## Test-file organization

No test files were added or split. Keep tests for each module grouped in the existing module-level test file unless a genuine package boundary requires separation.
