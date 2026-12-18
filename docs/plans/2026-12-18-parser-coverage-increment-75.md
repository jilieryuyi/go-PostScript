# VM stacks and execution context increment 75

Date: 2026-12-18

## Goal

Establish bounded VM state containers without coupling execution state to Lexer, Parser, or the object model.

## Implementation

- Added `vm/vm.go` with bounded `OperandStack` and `DictionaryStack`.
- Operand stack supports Push, Pop, Peek (top-relative), At (bottom-relative), Clear, Len, and Limit.
- Dictionary stack supports Push, Pop, Current, Len, and Lookup from newest dictionary to oldest; inner dictionaries shadow outer dictionaries.
- Added `ExecutionContext` owning independent operand/dictionary stacks and a deterministic work budget. `Tick` accounts one unit and returns `ErrExecutionLimit` once exhausted.
- Added typed sentinel errors for stack underflow, stack overflow, empty dictionary stack, and exhausted execution budget.
- Tests are consolidated in `vm/vm_test.go`; README documents the scope and current limitations.

## Increment tasks

- [x] P75-01: Define bounded operand stack and stack boundary errors.
- [x] P75-02: Define dictionary stack with top-down lookup and shadowing.
- [x] P75-03: Define execution context with independent stack state and budget accounting.
- [x] P75-04: Add concentrated tests for order, boundaries, nil receivers, shadowing, invalid keys, zero capacity, and budget exhaustion.
- [x] P75-05: Document VM foundation and explicit unimplemented semantics.
- [x] P75-06: Trigger Go CI and Runner Diagnostic.
- [ ] P75-07: Run gofmt, go test ./..., race, vet, fuzz, and collect real coverprofiles.
- [ ] P75-08: Verify Lexer / Parser statement coverage reaches 100.0% using actual coverprofile output.

## Validation and limitations

- Go CI run `50268679458` and Runner Diagnostic run `50268679350` were triggered by the source/test commits. At archive time both were queued; their job steps and final outcomes must be checked after completion.
- No local Go execution has been performed in this increment. No test pass or coverage percentage is claimed.
- Operator dispatch, procedure execution, name evaluation, standard system/user dictionary initialization, and integration of budget ticks into an interpreter loop remain unimplemented.

## Completion

The foundational VM stack/context API and tests are committed. Execution-based validation and Lexer / Parser 100% coverage acceptance remain pending.
