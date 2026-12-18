# Increment 260 — dictionary-stack operator semantics

## Goal
Align dictionary-stack lookup operators around the dictionary's scalar-key model, and strengthen boundary/atomicity coverage for dict, begin/end, where, load, store, and maxlength.

## Findings
- DictionaryStack.Lookup and Find already delegate key validation and access checks to Dictionary.Get.
- VM `load` adds an extra literal-name-only restriction, unlike `where` and `store`, which use the dictionary's scalar-key contract.
- `where` preflights its net stack growth before consuming the key; `begin` pushes to the dictionary stack before consuming its operand.
- `length` and `maxlength` are backed by live dictionary length and fixed capacity.

## Scope
- Remove the redundant literal-name-only gate from `load`; let DictionaryStack.Lookup validate supported scalar keys and propagate access errors.
- Add VM tests for load of non-name scalar keys, undefined scalar keys, composite-key rejection, and operand preservation on errors.
- Add dictionary-stack tests for readonly/executeonly/noaccess lookup propagation across nested dictionaries, store write failures, and where stack-overflow atomicity.
- Add boundary tests for zero-capacity dictionaries, length/maxlength after put/undef, and begin/end dictionary-stack overflow/underflow.
- Keep all VM tests in existing `vm/vm_test.go`; no new test files.
- Update cumulative records and mark validation accurately.

## Checklist
- [x] Inspect dictionary-stack and operator implementations.
- [x] Identify the load-only key-kind restriction as inconsistent with dictionary scalar-key lookup.
- [x] Align load with DictionaryStack.Lookup key validation.
- [x] Add scalar-key load and failure-atomicity tests.
- [x] Add dictionary-stack access and capacity boundary tests.
- [x] Inspect CI: Go CI run 50339007848 and Runner Diagnostic 50339007822 both failed with zero job steps; no tests executed. Local Go 1.23.2 is installed, but the repository is not checked out in the local container.
- [x] Update cumulative plan, log, status, and this plan.

## Validation
Go CI run 50339007848 and Runner Diagnostic 50339007822 both failed with zero job steps. No tests executed. Local Go 1.23.2 is installed, but there is no repository checkout in the local container, so gofmt/go test could not be run here. No passing test claim is made.
