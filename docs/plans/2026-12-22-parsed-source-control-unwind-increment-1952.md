# Increment 1952 — parsed-source control unwind and interpreter reuse

## Scope
Exercise control-flow unwinding through the complete PostScript source pipeline: source text → parser → object conversion → interpreter.

## Changes
Added a consolidated regression in the existing `vm/vm_test.go`:
- `{ 1 stop 2 } stopped 3`: verifies that `stop` is caught by `stopped`, pending procedure work is discarded, the boolean result is emitted, and following top-level work resumes.
- `0 { 1 add exit 99 } loop 7`: verifies that `exit` unwinds the nearest loop, skips the remainder of the loop body, and resumes following top-level work.
- After each scenario, executes another parsed program on the same interpreter and verifies the execution stack is empty, guarding against stale control markers and retained pending work.

The test remains in `vm/vm_test.go`; no new test file was created.

## Audit notes
Existing VM-level tests already cover nested stop/exit interactions, execution-budget exhaustion, panic/error cleanup, caller execution-stack restoration, and interpreter reuse. This increment adds source-pipeline integration rather than duplicating those lower-level cases.

## Validation
- Code commit: `1f382442418e26b6fd38b79e1b00763fc1a83bea`.
- Workflow lookup immediately after commit did not yet return a run.
- Previous workflow #5356 remains queued; its test job has not started.
- No local Go test, gofmt, Race, Fuzz, or Vet execution is claimed.

## Status
Integration tests added; hosted CI acceptance pending.
