# Increment 1348 — CI historical diagnostics and current-run isolation

Date: 2026-12-20  
Branch: `main`

## Current validation state

- Current source validation run: #3512, run ID `50586869300`, source commit `8519222d0bb212f272cf5dc6ee22c40db737402e`.
- Latest inspection: run status `queued`; its only `test` job is also `queued`; no runner logs or step results are available.
- Previous run #3511 was cancelled when the new source commit was pushed under the workflow's `cancel-in-progress: true` concurrency policy.
- No current-source test pass or failure is claimed.

## Historical failure evidence (older source revision only)

Inspected complete job logs for run #3491 (source `d7efde91d828744fc39d8fec749dce989d2a538d`). Its steps show:

- Go formatting check failed on `vm/vm.go`; Increment 1347 applied the corresponding formatting-only correction on current main.
- The historical race step could not build the VM test package because that revision's `vm/vm_test.go` referenced missing `ExecutionStack.At`.
- Historical Parser tests failed in several BOS/resolver/cursor/lexical-error expectations.
- Historical `go vet` repeated the missing `ExecutionStack.At` compile error.
- Lexer statement coverage reported 100.0%; Parser coverage enforcement also passed on that old run despite Parser behavioral tests failing.
- Lexer fuzz, Parser source fuzz, and Parser arbitrary-token fuzz completed successfully in that historical run.

These failures belong to the older `d7efde9` source revision and are not attributed to current main without confirmation. Coverage passing is not treated as a substitute for test success.

## Incremental plan and completion

- [x] Inspect current run #3512 and confirm it remains queued without logs.
- [x] Inspect #3491 job steps and logs to recover exact historical failure categories.
- [x] Separate old-source diagnostics from current-source evidence.
- [x] Record that Increment 1347 addressed the specific current-source gofmt defect.
- [ ] Wait for #3512 runner allocation and capture current-source test, race, fuzz, and vet results.
- [ ] Reproduce and fix only failures reported against #3512's source revision.
- [ ] Require `go test ./...`, 100% Lexer/Parser statement coverage, race tests, fuzz checks, and `go vet` to pass.

## Test organization

No test files were created, moved, or split in this increment. Keep Parser and VM tests consolidated by module.
