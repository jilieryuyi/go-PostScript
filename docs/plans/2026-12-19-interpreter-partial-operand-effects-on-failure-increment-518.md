# Increment 518 — Operand effects from earlier operators survive later failure

## Goal
Make the VM's failure semantics explicit for multi-operator programs: successful operand-stack operations completed before a later operator fails are retained; Execute does not provide whole-program operand-stack transactions.

## Checklist
- [x] Inspect `Interpreter.Execute` deferred cleanup and built-in arithmetic operator behavior.
- [x] Add one focused regression to existing `vm/vm_test.go`.
- [x] Execute `20 22 add` followed by a registered operator that returns a sentinel error.
- [x] Assert the later error remains discoverable, stack identities remain stable, dictionary entries remain unchanged, and the execution stack is cleared.
- [x] Assert the successful earlier arithmetic result `42` remains on the operand stack after the later failure.
- [x] Verify interpreter reuse after failure.
- [x] No production code change and no new test file.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...`; not executed through the current GitHub connection.
- [x] Record CI outcome after the source commit: Go CI Run 50415303875 and Runner Diagnostic Run 50415303933 both failed; job records expose `steps=null` and log retrieval returned `BlobNotFound`. Root cause unknown.

## Implementation
- Added `TestExecuteKeepsEarlierOperatorResultsWhenLaterOperatorFails` to `vm/vm_test.go`.
- This test distinguishes dictionary-stack structural rollback from operand-stack transactional rollback. The current contract restores dictionary-stack entries on any execution error but retains successful operand mutations already performed by earlier operators.
- No production behavior was changed.

## Validation
- Source commit: `0c5e6a5675c73f455222c2e0c43464e34400939b`.
- Local formatting and Go tests: not executed; no passing result is claimed.
- CI: Go CI Run 50415303875 and Runner Diagnostic Run 50415303933 both failed; job steps were unavailable (`steps=null`) and logs returned `BlobNotFound`. Root cause unknown; CI failure does not block further development.
