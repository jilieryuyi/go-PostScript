# Increment 280 — restore dictionary scopes after control-flow errors

## Goal
Prevent dictionary scopes opened by a failing procedure from leaking into subsequent interpreter executions. Preserve the exact dictionary-stack entries that existed at Execute entry, including entries that might be popped by an `end` before a later error.

## Audit findings
- The interpreter already clears its execution stack and restores the previous context execution-stack pointer on return.
- Dictionary operators mutate `Context.DictionaryStack` directly.
- A runtime error inside a loop/repeat body after `begin` previously returned without restoring that dictionary stack, so an inner dictionary could remain visible during interpreter reuse.
- Restoring only the entry depth is insufficient: an error may occur after `end` has popped a dictionary that was already present at Execute entry. The implementation therefore snapshots the exact dictionary pointers.

## Scope and checklist
- [x] Change `Interpreter.Execute` to use a named error return for cleanup decisions.
- [x] Snapshot dictionary-stack entries at Execute entry.
- [x] Restore and clear the mutated dictionary-stack backing entries on any execution error.
- [x] Preserve successful execution behavior; successful programs retain their resulting dictionary-stack state.
- [x] Add table-driven regressions for errors inside repeat and loop bodies after `dict begin`.
- [x] Assert original dictionary pointers and stack depth are restored.
- [x] Assert execution stack cleanup and successful interpreter reuse after each failure.
- [x] Keep tests in existing `vm/vm_test.go`; no new test file.
- [x] Archive this increment and update cumulative development records.
- [ ] Run gofmt, focused VM tests, and `go test ./...`.
- [ ] Inspect CI job steps and record whether test commands actually executed.

## Validation policy
Do not claim tests passed unless commands actually ran. CI runner failures with empty job-step lists are infrastructure failures and do not block subsequent increments.


## CI validation record
- Test commit: `975f318fc311048917fec6ba87db23a9a5a6c0a1`.
- Runner Diagnostic run `50346642337` (job `155312867245`) and Go CI run `50346642217` (job `155312868638`) both failed with `steps=null` and no job log URLs.
- No test command execution is evidenced. gofmt, focused VM tests, and `go test ./...` remain unverified; no pass is claimed.
