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
- [ ] Add constructor preflight validation.
- [ ] Add constructor rejection regressions to existing `vm/vm_test.go`.
- [ ] Inspect diff and CI outcomes.
- [ ] Update development plan, status, and log.

## Validation
Do not claim gofmt or Go tests passed unless executed. CI failure is non-blocking; report unavailable logs without guessing the cause.
