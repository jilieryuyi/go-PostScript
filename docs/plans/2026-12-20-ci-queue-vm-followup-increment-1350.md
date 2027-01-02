# Increment 1350 — CI queue and VM regression follow-up

Date: 2026-12-20  
Branch: `main`

## Evidence collected

- Canonical CI #3513 (run `50587078538`) targets source commit `79cb02931297d5a954613daac3827827d317a59d`.
- At the latest check, the run and its only `test` job remained `queued`; no runner logs or step outcomes exist.
- The previous #3512 run was cancelled when #3513 superseded its source revision. This is consistent with `cancel-in-progress: true`.
- Re-read current `vm/vm_test.go`: the two invalid `stack.values[index]` multi-value assignments fixed in Increment 1349 are absent.
- Re-read `vm/execution.go`: `ExecutionStack` exposes its current stack operations; the former historical `ExecutionStack.At` mismatch is not being reintroduced by this patch.
- VM tests remain in the consolidated `vm/vm_test.go`; parser tests remain grouped in `parser/parser_test.go`.

## Plan and completion

- [x] Recheck #3513 run and job state.
- [x] Confirm #3512 is cancelled/superseded, not a test failure.
- [x] Audit current VM test source for recurrence of the invalid two-result slice assignments.
- [x] Confirm test-file grouping remains intact.
- [x] Archive this CI/VM follow-up increment.
- [ ] Obtain runner allocation and actual #3513 step logs.
- [ ] Verify `go test ./...`, Lexer and Parser 100.0% statement coverage, race, fuzz, and `go vet ./...`.
- [ ] Fix only failures reproduced on the current source revision and archive each material fix.

## Decision

No further source change is justified without current-run evidence. Avoid pushing another Go-source commit while #3513 is queued, because the workflow cancels older runs on the same ref. Continue monitoring the existing run and resume targeted fixes once it starts.
