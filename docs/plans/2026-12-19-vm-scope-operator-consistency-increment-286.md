# Increment 286 — scope operators and dictionary-stack consistency

## Goal
Harden begin/end/currentdict/cleardictstack around malformed stack state, and verify nested scope/shadowing semantics with atomic failure behavior.

## Audit findings
- operatorBegin dereferences context, operand stack, and dictionary stack without checking all dependencies.
- operatorCurrentDict assumes both stacks and context are available.
- operatorEnd checks the permanent base but does not validate every dictionary entry before popping.
- operatorClearDictStack pops incrementally; a malformed lower temporary entry could cause partial clearing after valid upper entries were already removed.
- Existing DictionaryStack validation can be reused without adding test files.

## Scope
- Validate context and required stacks in begin/currentdict.
- Validate all dictionary stack entries before begin/end/cleardictstack mutation or inspection.
- Ensure cleardictstack fails atomically if any temporary entry is malformed.
- Add regression tests for nested begin/end lookup shadowing, begin operand preservation on stack overflow/malformed stack, currentdict malformed dependencies, and clear atomicity.
- Keep tests in vm/vm_test.go.

## Checklist
- [x] Audit scope operators and shared validation.
- [ ] Harden begin/currentdict preconditions.
- [ ] Validate complete dictionary stack before end/cleardictstack.
- [ ] Add nested-scope and shadowing tests.
- [ ] Add failure-atomicity and nil-dependency tests.
- [ ] Archive status and development log.
- [ ] Execute gofmt and Go tests if source can be obtained; report actual outcomes only.
- [ ] Inspect CI status; infrastructure failures do not block next increments.

## Validation policy
Do not mark tests passing without actual command output. Keep same-module tests consolidated in vm/vm_test.go.
