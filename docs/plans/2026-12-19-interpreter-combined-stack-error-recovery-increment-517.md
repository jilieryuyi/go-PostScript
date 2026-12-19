# Increment 517 — Combined operand/dictionary stack mutation on operator error

## Goal
Exercise the explicit-error path when a registered operator mutates the original operand stack, mutates the dictionary stack, and replaces the operand-stack pointer before returning an error.

## Checklist
- [x] Inspect `Interpreter.Execute` deferred pointer restoration and dictionary rollback.
- [x] Add one combined regression to existing `vm/vm_test.go`.
- [x] Verify the original operator error remains discoverable with `errors.Is` and retains operator context.
- [x] Verify original operand/dictionary stack pointers and prior execution-stack pointer are restored.
- [x] Verify dictionary entries and permanent dictionary metadata are restored.
- [x] Verify mutation performed on the original operand stack remains observable; this path restores stack identity, not operand contents.
- [x] Verify interpreter execution-stack cleanup and successful reuse.
- [x] No production code change and no new test file.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...`; not executed through the current GitHub connection.
- [ ] Record CI outcome after the source commit.

## Implementation
- Added `TestExecuteOperatorErrorRestoresReplacedOperandStackAndDictionaryEntries`.
- The operator pushes a value onto the original operand stack, pops the current dictionary, replaces the operand-stack pointer, then returns a sentinel error.
- The test explicitly documents that operand contents are not transactional: the original stack identity is restored and its pushed value remains.
- Plan archive is incremental; CI failures do not block unrelated work.

## Validation
- Source commit: `a9590514bfa9a8926ff9fa8fa997b5178909d690`.
- Local formatting and Go tests: not executed; no passing result is claimed.
- CI: pending.
