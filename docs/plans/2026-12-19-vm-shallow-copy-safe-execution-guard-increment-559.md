# Increment 559 — shallow-copy-safe execution guard

- Date: 2026-12-19
- Branch: `main`
- Scope: prevent shallow-copied ExecutionContext values from bypassing nested-execution protection.
- [x] Move the in-progress guard from the copied context value onto its shared OperandStack and DictionaryStack resources.
- [x] Reject reentry when either mutable runtime stack is already participating in an execution.
- [x] Release both resource guards through deferred cleanup.
- [x] Add grouped tests for shallow copies sharing only the operand stack or only the dictionary stack.
- [x] Keep tests in existing `vm/vm_test.go`; no new test file.
- [ ] Run `gofmt`, `go test ./vm`, and `go test ./...`; not executed through the current GitHub connection.
- [x] Record CI outcome: Go CI `50426888120` and Runner Diagnostic `50426888117` failed; job records expose no steps or log URLs and log retrieval returned BlobNotFound. Root cause and test outcome remain unknown.
