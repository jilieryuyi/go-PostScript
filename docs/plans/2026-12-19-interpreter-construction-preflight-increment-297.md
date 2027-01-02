# Increment 297 — interpreter construction preflight

## Goal
Reject incomplete or internally inconsistent ExecutionContext state at Interpreter construction, before an instance can be used to execute programs.

## Audit findings
- `NewInterpreter` checks the context pointer and dictionary-stack pointer, but does not check `OperandStack`.
- If a caller supplies a non-empty custom dictionary stack, dictionary bootstrap is skipped. A context whose operand stack is nil can therefore produce a seemingly valid Interpreter and fail only later during execution.
- The constructor also does not preflight malformed dictionary-stack entries or partially corrupted systemdict/userdict metadata.

## Scope
- Extend `NewInterpreter` preflight to require a non-nil operand stack, validate all existing dictionary-stack entries, and validate permanent dictionary metadata through `permanentDictionaryDepth`.
- Preserve support for valid custom non-empty dictionary stacks and the existing behavior that skips automatic bootstrap when dictionary capacity is insufficient.
- Add table-driven constructor regressions in existing `vm/vm_test.go` for nil operand stack, nil dictionary entry, and incomplete permanent metadata.
- Assert rejected construction does not change stack contents, permanent dictionary metadata, or a pre-existing context execution-stack pointer.

## Checklist
- [x] Inspect constructor and current lifecycle regression coverage.
- [x] Archive incremental plan before implementation.
- [x] Add constructor preflight validation: require OperandStack, validate dictionary entries, and validate permanent dictionary metadata.
- [x] Add table-driven constructor rejection regressions to existing `vm/vm_test.go`.
- [x] Inspect production/test diffs and final CI outcomes; Go CI and Runner Diagnostic both failed, with empty job step lists and undetermined cause.
- [x] Update development plan, status, and log.

## Validation
Do not claim gofmt or Go tests passed unless executed. CI failure is non-blocking; report unavailable logs without guessing the cause.


## Implementation record
- Production commit: `9ea216c7e3d55dd5a070a38c02734bf9c04a7f5d`.
- Test commit: `55c34613bb624c9132eeb19d0b1bd6082416776e`.
- `NewInterpreter` now rejects a nil operand stack, nil entries in the dictionary stack, and inconsistent permanent systemdict/userdict metadata before allocating/returning an interpreter.
- Existing valid custom dictionary stacks and the existing low-capacity bootstrap-skip behavior remain supported.
- Regression test `TestNewInterpreterRejectsMalformedExecutionContextAtomically` is in the existing `vm/vm_test.go`; it covers three malformed-context cases and verifies dictionary entries, metadata, and the pre-existing context execution-stack pointer are unchanged.
- No new test file was created.

## Validation record
- Source diffs were inspected.
- gofmt and Go tests have not been executed; no passing result is claimed.
- Go CI and Runner Diagnostic both completed with failure. Their job step lists were empty; no root cause is inferred.
