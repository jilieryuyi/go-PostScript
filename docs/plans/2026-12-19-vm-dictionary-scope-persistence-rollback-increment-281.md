# Increment 281 — successful dictionary persistence and rollback identity

## Goal
Lock down both sides of the Execute dictionary-stack contract: successful explicit dictionary changes persist, while failed execution restores the exact entry stack even if an entry dictionary was popped before the error.

## Audit findings
- Increment 280 introduced an exact pointer-sequence snapshot for error rollback.
- Its regression tests covered dictionaries opened inside failing repeat/loop procedures.
- The exact restoration branch also handles an `end` that pops a dictionary already present at Execute entry, but that case lacked direct coverage.
- Successful `begin` changes must remain visible across Execute calls; unconditional rollback would break persistent PostScript dictionary semantics.

## Scope and checklist
- [x] Add a regression that successfully performs `dict begin` and defines a name in the new dictionary.
- [x] Verify the successful dictionary scope remains on the stack after Execute returns.
- [x] Verify a subsequent Execute resolves the name from that persisted dictionary.
- [x] Add a regression that executes `end` against an entry dictionary and then raises an undefined-name error.
- [x] Verify error rollback restores the original depth and exact dictionary pointer identities.
- [x] Verify the restored dictionary remains searchable after the failed call.
- [x] Verify the execution stack is empty after rollback.
- [x] Keep tests in existing `vm/vm_test.go`; no new test file.
- [x] Archive this increment and update cumulative development records.
- [ ] Run gofmt, focused VM tests, and `go test ./...`.
- [ ] Inspect CI job steps and record whether test commands actually executed.

## Validation policy
No test pass is claimed without execution evidence. Empty CI runner jobs are recorded as infrastructure failures and do not block continued development.


## CI validation record
- Test commit: `c2c308c0cefa5a6d965a4b00db5ac7e4b3adaa9e`.
- Runner Diagnostic run `50346977393` (job `155314025423`) and Go CI run `50346977199` (job `155314026409`) both failed with `steps=null` and no job log URLs.
- No test command execution is evidenced. gofmt, focused VM tests, and `go test ./...` remain unverified; no pass is claimed.
