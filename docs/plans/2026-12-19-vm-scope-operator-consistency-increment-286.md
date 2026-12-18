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
- [x] Harden begin/currentdict preconditions.
- [x] Validate complete dictionary stack before end/cleardictstack.
- [x] Add nested-scope and shadowing tests.
- [x] Add failure-atomicity and nil-dependency tests.
- [x] Archive status and development log.
- [ ] Execute gofmt and Go tests; local repository clone is currently blocked by github.com DNS resolution.
- [x] Inspect CI jobs; both failed before exposing steps.

## Validation policy
Do not mark tests passing without actual command output. Keep same-module tests consolidated in vm/vm_test.go.


## Implementation record
- Hardened `begin` and `currentdict` against nil context/operand/dictionary stacks and malformed existing dictionary entries.
- `end` and `cleardictstack` now validate the complete dictionary stack before any pop, preventing partial mutation when a lower temporary entry is malformed.
- Added nested begin/end shadowing, overflow preservation, malformed-stack atomicity, and currentdict dependency tests in `vm/vm_test.go`.
- Implementation commit: `77d788142953e1b70286efe4288bf1756aae1d30`.
- Test commit: `03fa5765286da72af214cf16c9be79d737f100fa`.


## CI inspection record
- Go CI run `50349126214`, job `155321443908` (`test`): failed with null `steps` and `logs_url`.
- Runner Diagnostic run `50349126200`, job `155321442221`: failed with null `steps` and `logs_url`.
- Both runs correspond to test commit `03fa5765286da72af214cf16c9be79d737f100fa`. There is no evidence that gofmt or Go tests ran.
